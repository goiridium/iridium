import test from 'node:test';
import assert from 'node:assert/strict';

import { createHistoryReturn, isHistoryRestore } from '../../static/js/utils/history_return.js';

function fakeTarget() {
    const listeners = new Map();
    return {
        addEventListener(type, handler) {
            listeners.set(type, [...(listeners.get(type) || []), handler]);
        },
        removeEventListener(type, handler) {
            listeners.set(type, (listeners.get(type) || []).filter(h => h !== handler));
        },
        dispatch(type, event) {
            (listeners.get(type) || []).forEach(handler => handler(event));
            return event;
        },
        count(type) {
            return (listeners.get(type) || []).length;
        },
    };
}

// A session history of three entries, a to c, on b. traverseTo moves to an
// entry and reports the change as the Navigation API does.
function fakeWindow() {
    const navigation = fakeTarget();
    const entries = ['a', 'b', 'c'].map(key => ({ key }));
    navigation.entries = () => entries;
    navigation.currentEntry = entries[1];
    navigation.traversals = [];
    navigation.traverse = (key, navigationType = 'traverse') => {
        const from = navigation.currentEntry;
        navigation.currentEntry = entries.find(entry => entry.key === key);
        navigation.dispatch('currententrychange', { navigationType, from });
    };
    navigation.traverseTo = (key) => {
        navigation.traversals.push(key);
        navigation.traverse(key);
        return { committed: Promise.resolve(), finished: Promise.resolve() };
    };
    const documentRef = fakeTarget();
    return { navigation, document: documentRef };
}

function restore(windowRef) {
    let prevented = false;
    windowRef.document.dispatch('htmx:before:history:restore', { preventDefault: () => { prevented = true; } });
    return prevented;
}

test('a cancelled Back returns to the entry it left without loading its page again', () => {
    const windowRef = fakeWindow();
    const historyReturn = createHistoryReturn(windowRef);
    historyReturn.start();

    windowRef.navigation.traverse('a');
    assert.equal(historyReturn.entryLeft(), 'b');
    assert.equal(historyReturn.returnTo('b'), true);
    assert.deepEqual(windowRef.navigation.traversals, ['b']);
    assert.equal(windowRef.navigation.currentEntry.key, 'b');
    assert.equal(restore(windowRef), true, 'the form page was loaded again');

    // The next Back is restored as usual.
    windowRef.navigation.traverse('a');
    assert.equal(restore(windowRef), false);
});

test('a return htmx never restored ends with the next change of entry', () => {
    const windowRef = fakeWindow();
    const historyReturn = createHistoryReturn(windowRef);
    historyReturn.start();

    // htmx restores only entries it wrote, so it may not restore this one.
    windowRef.navigation.traverse('a');
    historyReturn.returnTo('b');
    windowRef.navigation.traverse('c', 'push');
    windowRef.navigation.traverse('b');
    assert.equal(restore(windowRef), false, 'a later Back to the entry was not restored');
});

test('only the entry the last traversal reached has an entry left', () => {
    const windowRef = fakeWindow();
    const historyReturn = createHistoryReturn(windowRef);
    historyReturn.start();

    assert.equal(historyReturn.entryLeft(), null);
    windowRef.navigation.traverse('c', 'push');
    assert.equal(historyReturn.entryLeft(), null);
    windowRef.navigation.traverse('a');
    assert.equal(historyReturn.entryLeft(), 'c');
    assert.equal(historyReturn.returnTo('gone'), false);
    assert.deepEqual(windowRef.navigation.traversals, []);
});

test('a traversal that fails ends the return', async () => {
    const windowRef = fakeWindow();
    windowRef.navigation.traverseTo = () => ({
        committed: Promise.reject(new Error('aborted')),
        finished: Promise.reject(new Error('aborted')),
    });
    const historyReturn = createHistoryReturn(windowRef);
    historyReturn.start();

    windowRef.navigation.traverse('a');
    assert.equal(historyReturn.returnTo('b'), true);
    await new Promise(resolve => setTimeout(resolve, 0));
    windowRef.navigation.currentEntry = windowRef.navigation.entries()[1];
    assert.equal(restore(windowRef), false);
});

test('without the Navigation API the address stays where the traversal put it', () => {
    const documentRef = fakeTarget();
    const historyReturn = createHistoryReturn({ document: documentRef });
    historyReturn.start();
    assert.equal(historyReturn.entryLeft(), null);
    assert.equal(historyReturn.returnTo('b'), false);
    assert.equal(documentRef.count('htmx:before:history:restore'), 0);
    assert.doesNotThrow(() => createHistoryReturn(undefined).stop());
});

test('stop removes the listeners', () => {
    const windowRef = fakeWindow();
    const historyReturn = createHistoryReturn(windowRef);
    historyReturn.start();
    historyReturn.stop();
    assert.equal(windowRef.navigation.count('currententrychange'), 0);
    assert.equal(windowRef.document.count('htmx:before:history:restore'), 0);
});

test('a restore request is the one htmx marks as one', () => {
    assert.equal(isHistoryRestore({ request: { headers: { 'HX-History-Restore-Request': 'true' } } }), true);
    assert.equal(isHistoryRestore({ request: { headers: {} } }), false);
    assert.equal(isHistoryRestore(undefined), false);
});
