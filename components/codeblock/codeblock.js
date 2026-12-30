(function () {
  "use strict";

  const COPY_BUTTON = '[data-slot="code-block-copy-button"]';

  // CodeBlockCopyButton's copied state: the attribute, the label, the icon
  // and the text of the live region that follows the button.
  function setCopied(button, copied) {
    if (copied) button.setAttribute("data-copied", "true");
    else button.removeAttribute("data-copied");
    // A label passed in Attributes stays, like a prop after shadcn's own.
    if (button.getAttribute("aria-label") === (copied ? "Copy" : "Copied")) {
      button.setAttribute("aria-label", copied ? "Copied" : "Copy");
    }
    const icon = button.querySelector("svg");
    const other = button.querySelector("template");
    if (icon && other) {
      const next = other.content.firstElementChild;
      icon.replaceWith(next);
      other.content.append(icon);
    }
    const live = button.nextElementSibling;
    if (live) live.textContent = copied ? "Copied" : "";
  }

  document.addEventListener("click", (e) => {
    const button = e.target instanceof Element && e.target.closest(COPY_BUTTON);
    if (!button || button.disabled) return;
    navigator.clipboard
      ?.writeText(button.getAttribute("data-templ-value") || "")
      .then(() => {
        if (button.hasAttribute("data-copied")) return;
        setCopied(button, true);
        setTimeout(() => setCopied(button, false), 2000);
      })
      .catch(() => {});
  });
})();
