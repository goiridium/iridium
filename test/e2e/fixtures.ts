/**
 * Shared Playwright entry point for the E2E specs. Import `test` and `expect`
 * from here instead of '@playwright/test'.
 *
 * Every test starts from the seeded server state: the auto fixture below calls
 * POST /e2e/reset first, so a spec that edits or creates records can never
 * change what a later spec sees.
 *
 * Every test also fails when a page in its browser context throws an uncaught
 * error or reports a Content-Security-Policy violation, even if its own
 * assertions passed. A test that causes one on purpose lists it with
 * `test.use({ allowedPageProblems: [/pattern/] })`. Playwright takes a list of
 * two for a value and its options, so join two patterns into one.
 *
 * A test that fails also lists the requests that had no answer yet.
 *
 * Every worker starts its own E2E server on a free port, with its own
 * in-memory database and stored files, so specs in different workers never
 * see each other's changes. Set E2E_SERVER_URL to run against a server that
 * is already running instead (with --workers=1, since they would share it).
 */
import { test as base, expect, type Request } from '@playwright/test';
import { spawn, type ChildProcess } from 'child_process';
import * as fs from 'fs';
import * as net from 'net';
import * as os from 'os';
import * as path from 'path';
import { repoRoot, serverBinary } from './global-setup';

export * from '@playwright/test';

/** WebKit and Firefox report the live stream a page load cuts off, and WebKit scripts still on their way. */
export const cutOffByLoad = /\/ir\/sse\S* (due to access control checks|was interrupted while the page was loading)|Importing a module script failed/;

// Files this worker's server stores, and the files its specs upload. Specs
// run in one worker process each, so the process id keeps them apart.
const workerDir = path.join(os.tmpdir(), `iridium-e2e-${process.pid}`);

/** Root of the stored files of the server this worker's specs talk to. */
export function e2eFilesRoot(): string {
  return process.env.E2E_SERVER_URL ? path.join(os.tmpdir(), 'iridium-e2e-files') : path.join(workerDir, 'files');
}

/** A path for a file a spec writes and then uploads, private to this worker. */
export function e2eTempPath(name: string): string {
  const dir = path.join(workerDir, 'inputs');
  fs.mkdirSync(dir, { recursive: true });
  return path.join(dir, name);
}

type Fixtures = {
  resetServerState: void;
  allowedPageProblems: RegExp[];
  failOnPageProblems: void;
  unansweredRequests: void;
};

type WorkerFixtures = {
  e2eServerURL: string;
};

function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const server = net.createServer();
    server.unref();
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address() as net.AddressInfo;
      server.close(() => resolve(port));
    });
  });
}

async function waitUntilServing(url: string, server: ChildProcess, output: () => string) {
  const deadline = Date.now() + 30_000;
  while (Date.now() < deadline) {
    if (server.exitCode !== null) throw new Error(`The E2E server exited with ${server.exitCode}:\n${output()}`);
    try {
      if ((await fetch(`${url}/test/city`)).ok) return;
    } catch {
      // Not listening yet.
    }
    await new Promise(resolve => setTimeout(resolve, 100));
  }
  throw new Error(`The E2E server did not answer at ${url} within 30 seconds:\n${output()}`);
}

export const test = base.extend<Fixtures, WorkerFixtures>({
  e2eServerURL: [
    async ({}, use) => {
      if (process.env.E2E_SERVER_URL) {
        await use(process.env.E2E_SERVER_URL);
        return;
      }
      fs.rmSync(workerDir, { recursive: true, force: true });
      const port = await freePort();
      let output = '';
      const server = spawn(serverBinary, [], {
        cwd: repoRoot,
        env: { ...process.env, E2E_PORT: String(port), E2E_FILES_ROOT: e2eFilesRoot() },
        stdio: ['ignore', 'pipe', 'pipe'],
      });
      const collect = (chunk: Buffer) => { output = (output + chunk.toString()).slice(-10_000); };
      server.stdout!.on('data', collect);
      server.stderr!.on('data', chunk => {
        collect(chunk);
        process.stderr.write(chunk);
      });
      // The port was found free on IPv4 only, and "localhost" may resolve to
      // IPv6 first, so name the address the server is known to own.
      const url = `http://127.0.0.1:${port}`;
      try {
        await waitUntilServing(url, server, () => output);
        await use(url);
      } finally {
        if (server.exitCode === null) {
          const exited = new Promise(resolve => server.once('exit', resolve));
          server.kill();
          await exited;
        }
        fs.rmSync(workerDir, { recursive: true, force: true });
      }
    },
    { scope: 'worker', timeout: 60_000 },
  ],

  // On macOS, the 64th page one of Playwright's WebKit browsers opens never
  // loads: it takes its address and sends no request. A worker can run more
  // tests than that, so WebKit gets a new browser well before.
  browser: [
    async ({ browser, browserName, playwright }, use) => {
      if (browserName !== 'webkit') {
        await use(browser);
        return;
      }
      const firstNewContext = browser.newContext.bind(browser);
      let current = browser;
      let pages = 0;
      browser.newContext = async options => {
        if (pages >= 40 && current.contexts().length === 0) {
          await current.close();
          current = await playwright.webkit.launch();
          pages = 0;
        }
        const context = await (current === browser ? firstNewContext(options) : current.newContext(options));
        context.on('page', () => { pages++; });
        return context;
      };
      await use(browser);
      if (current !== browser) await current.close();
    },
    { scope: 'worker' },
  ],

  baseURL: async ({ e2eServerURL }, use) => {
    await use(e2eServerURL);
  },

  resetServerState: [
    async ({ request }, use) => {
      const response = await request.post('/e2e/reset');
      expect(response.status(), 'POST /e2e/reset should restore the seed data').toBe(204);
      await use();
    },
    { auto: true },
  ],

  allowedPageProblems: [[], { option: true }],

  failOnPageProblems: [
    async ({ context, allowedPageProblems }, use, testInfo) => {
      const problems: string[] = [];
      const record = (problem: string) => {
        if (!allowedPageProblems.some(pattern => pattern.test(problem))) problems.push(problem);
      };

      context.on('weberror', error => record(`page error: ${error.error().stack || error.error().message}`));
      await context.exposeBinding('__e2eReportViolation', (_source, violation: string) => record(`CSP violation: ${violation}`));
      await context.addInitScript(() => {
        document.addEventListener('securitypolicyviolation', event => {
          const where = event.sourceFile ? ` at ${event.sourceFile}:${event.lineNumber}` : '';
          (window as any).__e2eReportViolation?.(`${event.violatedDirective} ${event.blockedURI || 'inline'}${where}`);
        });
      });

      await use();

      if (problems.length === 0) return;
      if (testInfo.status !== 'passed') {
        // The test already failed; keep its own error first.
        await testInfo.attach('page problems', { body: problems.join('\n') });
        return;
      }
      throw new Error(`The page reported problems the test did not expect:\n${problems.join('\n')}`);
    },
    { auto: true },
  ],

  unansweredRequests: [
    async ({ context }, use, testInfo) => {
      const sent = new Map<Request, number>();
      context.on('request', request => { sent.set(request, Date.now()); });
      context.on('requestfinished', request => { sent.delete(request); });
      context.on('requestfailed', request => { sent.delete(request); });

      await use();

      // The live stream is never done.
      const waiting = [...sent].filter(([request]) => !request.url().includes('/ir/sse'));
      if (testInfo.status === testInfo.expectedStatus || waiting.length === 0) return;
      const lines = waiting.map(([request, at]) => `${request.method()} ${request.url()}, sent ${Date.now() - at} ms ago`);
      await testInfo.attach('requests without an answer', { body: lines.join('\n') });
    },
    { auto: true },
  ],
});
