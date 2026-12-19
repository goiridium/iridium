import type { Locator } from '@playwright/test';

/**
 * The ancestors of a control that clip what is drawn within `ring` pixels of
 * it, a focus ring's width, as their class names: empty when the ring has room
 * to be seen. An ancestor clips when its overflow isn't visible, and it clips
 * at the inside of its borders.
 */
export function ringCutBy(control: Locator, ring: number): Promise<string[]> {
  return control.evaluate((element, ring) => {
    const box = element.getBoundingClientRect(), cut: string[] = [];
    for (let el = element.parentElement; el; el = el.parentElement) {
      const style = getComputedStyle(el);
      if (style.overflowX === 'visible' && style.overflowY === 'visible') continue;
      const outer = el.getBoundingClientRect();
      const left = outer.left + el.clientLeft, top = outer.top + el.clientTop;
      const right = left + el.clientWidth, bottom = top + el.clientHeight;
      if (box.left - ring < left - 0.5 || box.top - ring < top - 0.5 || box.right + ring > right + 0.5 || box.bottom + ring > bottom + 0.5) {
        cut.push(el.className);
      }
    }
    return cut;
  }, ring);
}
