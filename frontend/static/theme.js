"use strict";

// Runs before the first paint. Signed-in pages name the chosen theme in
// data-appearance; the login page uses what this browser showed last.
(() => {
  const root = document.documentElement;
  const storageKey = "finly_appearance";
  const deviceIsDark = matchMedia("(prefers-color-scheme: dark)");
  let theme = root.dataset.appearance;
  let accent = root.dataset.accent;

  const show = () => {
    const dark = theme === "dark" || (theme !== "light" && deviceIsDark.matches);
    root.dataset.theme = dark ? "dark" : "light";
    root.dataset.accent = accent || "green";
    document.querySelector('meta[name="theme-color"]').content = dark ? "#1b232a" : "#ffffff";
  };

  window.setAppearance = (nextTheme, nextAccent) => {
    theme = nextTheme;
    accent = nextAccent;
    try {
      localStorage.setItem(storageKey, JSON.stringify({ theme, accent }));
    } catch {
      // Without storage only the login page falls back to the default colours.
    }
    show();
  };

  if (theme) {
    window.setAppearance(theme, accent);
  } else {
    try {
      ({ theme, accent } = JSON.parse(localStorage.getItem(storageKey)) ?? {});
    } catch {
      // Keep the defaults.
    }
    show();
  }
  deviceIsDark.addEventListener("change", show);
})();
