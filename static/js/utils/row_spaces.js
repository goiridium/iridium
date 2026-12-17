// Row spaces //
//
// An infinite table keeps a window of pages loaded and stands in for the
// pages outside it with one space above the loaded rows and one below, so
// its scrollbar covers every row of the result. These helpers size the
// spaces: a page the reader has seen keeps its measured height, and a page
// not seen yet is as tall as its rows at the average measured row height.

// The row height, in CSS pixels, until a page has been measured.
const DEFAULT_ROW_HEIGHT = 44;

// How many page heights are kept; the oldest measurement goes first.
const MAX_MEASURED_PAGES = 2000;

// The tallest the spaces and rows together may grow, in CSS pixels.
// Chromium and WebKit stop drawing an element at 33,554,432 device pixels,
// fewer CSS pixels at a higher pixel ratio, and Firefox at about 17.9
// million CSS pixels; this keeps well under both.
export function tallestRowSpace(pixelRatio = 1) {
    const ratio = Number.isFinite(pixelRatio) && pixelRatio > 1 ? pixelRatio : 1;
    return Math.floor(16_000_000 / ratio);
}

// The factor that shrinks the spaces when the rows outside the window would
// need more height than is left under the cap; 1 when they fit.
export function rowSpaceScale(outside, inside, cap) {
    if (!(outside > 0)) return 1;
    const room = Math.max(0, cap - Math.max(0, inside || 0));
    return Math.min(1, room / outside);
}

// A space that drifted while the reader scrolled keeps its height, so the
// rows in view stay put, unless it is less than half or more than double
// its true height; then it goes back to that.
export function steadyRowSpace(current, full) {
    if (!(full > 0)) return 0;
    if (!(current >= full / 2) || current > full * 2) return full;
    return current;
}

// The heights of a result's pages, measured or estimated. The object is
// frozen, so Alpine keeps it as it is rather than wrapping it in a proxy.
export function createPageHeights({ defaultRowHeight = DEFAULT_ROW_HEIGHT } = {}) {
    let total = 0;
    let perPage = 1;
    // page -> { height, rows }, in the order the pages were measured.
    const measured = new Map();
    let measuredHeight = 0;
    let measuredRows = 0;
    // The measured pages in order, with their running difference from the
    // average; rebuilt after any change.
    let index = null;

    const lastPage = () => Math.max(1, Math.ceil(total / perPage));

    const rowsIn = (page) => {
        if (!Number.isInteger(page) || page < 1 || page > lastPage()) return 0;
        return Math.max(0, Math.min(perPage, total - (page - 1) * perPage));
    };

    // The average measured row height. The last page is left out while
    // others are measured: it is often short, and the result's last row has
    // no border below it, so it says less of the pages not seen yet.
    const rowHeight = () => {
        let height = measuredHeight;
        let rows = measuredRows;
        const last = measured.get(lastPage());
        if (last && rows > last.rows) {
            height -= last.height;
            rows -= last.rows;
        }
        return rows > 0 ? height / rows : defaultRowHeight;
    };

    const drop = (page) => {
        const entry = measured.get(page);
        if (!entry) return;
        measuredHeight -= entry.height;
        measuredRows -= entry.rows;
        measured.delete(page);
        index = null;
    };

    const forget = () => {
        measured.clear();
        measuredHeight = 0;
        measuredRows = 0;
        index = null;
    };

    // A new page size makes every measurement wrong; a new total only those
    // of the pages whose row count it changed.
    const configure = ({ total: nextTotal, perPage: nextPerPage } = {}) => {
        const size = Math.max(1, Math.floor(Number(nextPerPage) || 1));
        if (size !== perPage) forget();
        perPage = size;
        total = Math.max(0, Math.floor(Number(nextTotal) || 0));
        for (const [page, entry] of measured) {
            if (entry.rows !== rowsIn(page)) drop(page);
        }
        index = null;
    };

    // Records a whole page's height; a page missing rows is not measured.
    const measure = (page, height, rows) => {
        if (!(height > 0) || !(rows > 0) || rows !== rowsIn(page)) return false;
        drop(page);
        measured.set(page, { height, rows });
        measuredHeight += height;
        measuredRows += rows;
        if (measured.size > MAX_MEASURED_PAGES) drop(measured.keys().next().value);
        index = null;
        return true;
    };

    const buildIndex = () => {
        if (index) return index;
        const average = rowHeight();
        const pages = [...measured.keys()].sort((a, b) => a - b);
        const sums = [];
        let sum = 0;
        for (const page of pages) {
            const entry = measured.get(page);
            sum += entry.height - entry.rows * average;
            sums.push(sum);
        }
        index = { average, pages, sums };
        return index;
    };

    // The offset of a page's top from the first row's top. Past the last
    // page, it is the height of the whole result.
    const top = (page) => {
        const { average, pages, sums } = buildIndex();
        const p = Math.min(Math.max(1, Math.floor(page) || 1), lastPage() + 1);
        let lo = 0;
        let hi = pages.length;
        while (lo < hi) {
            const mid = (lo + hi) >> 1;
            if (pages[mid] < p) lo = mid + 1;
            else hi = mid;
        }
        return Math.min(total, (p - 1) * perPage) * average + (lo > 0 ? sums[lo - 1] : 0);
    };

    const height = (page) => {
        const rows = rowsIn(page);
        if (rows === 0) return 0;
        return measured.get(page)?.height ?? rows * rowHeight();
    };

    // The height of the pages from one page through another.
    const between = (from, through) => {
        const first = Math.max(1, Math.floor(from));
        const end = Math.min(lastPage(), Math.floor(through));
        if (!(end >= first)) return 0;
        return Math.max(0, top(end + 1) - top(first));
    };

    // The page at an offset from the first row's top, and how far into it.
    const at = (offset) => {
        const last = lastPage();
        if (!(offset > 0)) return { page: 1, fraction: 0 };
        if (offset >= top(last + 1)) return { page: last, fraction: 1 };
        let lo = 1;
        let hi = last;
        while (lo < hi) {
            const mid = (lo + hi + 1) >> 1;
            if (top(mid) <= offset) lo = mid;
            else hi = mid - 1;
        }
        const size = height(lo);
        return { page: lo, fraction: size > 0 ? Math.min(1, (offset - top(lo)) / size) : 0 };
    };

    // The offset of a place given as a page and how far into it.
    const offset = (page, fraction = 0) => {
        const p = Math.min(Math.max(1, Math.floor(page) || 1), lastPage());
        const f = Math.min(1, Math.max(0, Number(fraction) || 0));
        return top(p) + f * height(p);
    };

    return Object.freeze({
        configure,
        measure,
        forget,
        lastPage,
        rowsIn,
        rowHeight,
        height,
        top,
        between,
        at,
        offset,
        total: () => total,
        perPage: () => perPage,
    });
}
