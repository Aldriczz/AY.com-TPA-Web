const focusable = "a[href], button:not(:disabled), input:not(:disabled):not([hidden]), select, textarea, [tabindex='0']";

// Escape closes only the newest dialog.
const open: HTMLElement[] = [];

// Keeps the keyboard inside an open dialog, closes it with Escape or a click beside it, and gives the focus back afterwards.
export function dialog(node: HTMLElement, close: () => void) {
  const opener = document.activeElement;
  const backdrop = node.parentElement;
  let onClose = close;
  node.setAttribute("role", "dialog");
  node.setAttribute("aria-modal", "true");
  node.tabIndex = -1;
  node.focus();

  // On the document: the focus falls back to the page when a button inside the dialog removes itself.
  function onKeydown(event: KeyboardEvent) {
    if (open[open.length - 1] !== node) return;
    if (event.key === "Escape") {
      onClose();
      return;
    }
    if (event.key !== "Tab") return;
    const items = [...node.querySelectorAll<HTMLElement>(focusable)].filter(item => item.offsetParent !== null);
    if (items.length === 0) return;
    const edge = event.shiftKey ? items[0] : items[items.length - 1];
    const outside = !node.contains(document.activeElement);
    if (outside || document.activeElement === edge || (event.shiftKey && document.activeElement === node)) {
      event.preventDefault();
      items[event.shiftKey ? items.length - 1 : 0].focus();
    }
  }

  function onBackdropClick(event: MouseEvent) {
    if (event.target === backdrop) onClose();
  }

  backdrop?.addEventListener("click", onBackdropClick);
  open.push(node);
  document.addEventListener("keydown", onKeydown);
  return {
    update(next: () => void) { onClose = next; },
    destroy() {
      backdrop?.removeEventListener("click", onBackdropClick);
      open.splice(open.indexOf(node), 1);
      document.removeEventListener("keydown", onKeydown);
      if (opener instanceof HTMLElement) opener.focus();
    },
  };
}
