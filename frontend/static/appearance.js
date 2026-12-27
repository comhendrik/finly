"use strict";

// Applies a chosen theme or base colour at once and saves it in the account.
(() => {
  const form = document.getElementById("appearance");
  if (!form) return;
  const error = form.querySelector("[role=alert]");
  let saved = { theme: form.elements.theme.value, accent: form.elements.accent.value };
  let queue = Promise.resolve();
  let pending = 0;

  const show = ({ theme, accent }) => {
    form.elements.theme.value = theme;
    form.elements.accent.value = accent;
    window.setAppearance(theme, accent);
  };

  // Changes are saved one after the other, so that the last one wins.
  form.addEventListener("change", ({ target }) => {
    const change = { [target.name]: target.value };
    window.setAppearance(form.elements.theme.value, form.elements.accent.value);
    error.hidden = true;
    pending++;
    queue = queue.then(async () => {
      let failed = false;
      try {
        const response = await fetch(form.action, { method: "POST", body: new URLSearchParams(change) });
        if (response.status !== 204) throw new Error(`status ${response.status}`);
        saved = { ...saved, ...change };
      } catch {
        failed = true;
      }
      pending--;
      if (failed) error.hidden = false;
      if (pending === 0) show(saved);
    });
  });
  form.addEventListener("submit", (event) => event.preventDefault());
})();
