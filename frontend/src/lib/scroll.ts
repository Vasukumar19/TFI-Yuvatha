export function scrollToElement(el: HTMLElement | null | undefined, block: ScrollLogicalPosition = 'start') {
  if (!el) return;
  window.requestAnimationFrame(() => {
    el.scrollIntoView({ behavior: 'smooth', block });
  });
}
