"use strict";

// Draws the charts of the statistics page as SVG. The numbers come from the
// JSON block in the page; colours are CSS variables, so themes apply at once.
(() => {
  const source = document.getElementById("chart-data");
  if (!source) return;
  const data = JSON.parse(source.textContent);
  const HEIGHT = 240;
  const MARGIN = { top: 12, right: 12, bottom: 26, left: 58 };
  const euro = new Intl.NumberFormat("de-DE", { style: "currency", currency: "EUR" });
  const axisNumber = new Intl.NumberFormat("de-DE", { maximumFractionDigits: 2 });

  const svg = (name, attributes = {}, parent) => {
    const node = document.createElementNS("http://www.w3.org/2000/svg", name);
    for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, value);
    parent?.append(node);
    return node;
  };
  const html = (name, className, text, parent) => {
    const node = document.createElement(name);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    parent?.append(node);
    return node;
  };

  const periodDate = (key) => new Date(Number(key.slice(0, 4)), Number(key.slice(5) || 1) - 1, 1);
  const longLabel = (key) => key.length === 4 ? key : periodDate(key).toLocaleDateString("de-DE", { month: "long", year: "numeric" });
  const shortLabel = (key, index) => {
    if (key.length === 4) return key;
    const month = periodDate(key).toLocaleDateString("de-DE", { month: "short" }).replace(".", "");
    return index === 0 || key.endsWith("-01") ? `${month} ${key.slice(2, 4)}` : month;
  };

  /** Round axis steps that cover the range and always include zero. */
  function ticks(min, max) {
    const span = max - min || 1;
    const power = 10 ** Math.floor(Math.log10(span / 4));
    const step = [1, 2, 2.5, 5, 10].map((factor) => factor * power).find((size) => span / size <= 4.5);
    const result = [];
    for (let i = Math.floor(min / step + 1e-9); i <= Math.ceil(max / step - 1e-9); i++) result.push(i * step);
    return result.length > 1 ? result : [0, step];
  }

  /** A bar from the baseline whose far end has rounded corners. */
  function bar(x, base, width, end) {
    const radius = Math.min(4, width / 2, Math.abs(end - base));
    const inner = end + Math.sign(base - end) * radius;
    return `M${x},${base}V${inner}Q${x},${end} ${x + radius},${end}H${x + width - radius}Q${x + width},${end} ${x + width},${inner}V${base}Z`;
  }

  /**
   * config: titles and labels per slot, series [{name, color, values, line}],
   * domain [min, max], draw(frame) and optionally rows(index) for the tooltip.
   */
  function chart(host, config) {
    const { titles, labels, series, draw } = config;
    if (series.length > 1) {
      const legend = html("div", "chart-legend", undefined, host);
      for (const item of series) {
        const entry = html("span", "", undefined, legend);
        html("i", config.lines ? "line" : "", undefined, entry).style.background = item.color;
        entry.append(item.name);
      }
    }
    const plot = html("div", "chart-plot", undefined, host);
    plot.tabIndex = 0;
    plot.setAttribute("role", "group");
    plot.setAttribute("aria-label", `${host.getAttribute("aria-label")}. Mit den Pfeiltasten lassen sich einzelne Werte ablesen.`);
    const tooltip = html("div", "chart-tooltip", undefined, plot);
    tooltip.setAttribute("role", "status");
    tooltip.hidden = true;

    let root;
    let marker;
    let frame;
    let active = -1;

    function render() {
      const width = plot.clientWidth;
      if (!width) return;
      root?.remove();
      root = svg("svg", { width, height: HEIGHT, "aria-hidden": "true" });
      plot.prepend(root);
      const steps = ticks(...config.domain);
      const low = steps[0];
      const high = steps[steps.length - 1];
      const innerHeight = HEIGHT - MARGIN.top - MARGIN.bottom;
      const slot = (width - MARGIN.left - MARGIN.right) / titles.length;
      const y = (value) => MARGIN.top + (high - value) / (high - low) * innerHeight;
      const center = (index) => MARGIN.left + slot * (index + 0.5);
      frame = { width, slot, center };

      marker = svg("rect", { class: "chart-marker", y: MARGIN.top, height: innerHeight, visibility: "hidden" }, root);
      for (const value of steps) {
        svg("line", { class: value === 0 ? "chart-zero" : "chart-gridline", x1: MARGIN.left, x2: width - MARGIN.right, y1: y(value), y2: y(value) }, root);
        svg("text", { class: "chart-tick", x: MARGIN.left - 8, y: y(value) + 4, "text-anchor": "end" }, root).textContent = axisNumber.format(value);
      }
      const every = Math.ceil(config.labelWidth / slot);
      labels.forEach((label, index) => {
        if (index % every) return;
        svg("text", { class: "chart-tick", x: center(index), y: HEIGHT - 7, "text-anchor": "middle" }, root).textContent = label;
      });
      draw({ root, slot, center, y });
      if (active >= 0) select(active);
    }

    function select(index) {
      active = Math.max(0, Math.min(titles.length - 1, index));
      const markerWidth = config.lines ? 1 : frame.slot;
      marker.setAttribute("x", frame.center(active) - markerWidth / 2);
      marker.setAttribute("width", markerWidth);
      marker.setAttribute("visibility", "visible");
      tooltip.replaceChildren();
      html("div", "chart-tooltip-title", titles[active], tooltip);
      for (const item of series) {
        const value = item.values[active];
        if (value === undefined || (config.hideZero && !value)) continue;
        const row = html("div", "chart-tooltip-row", undefined, tooltip);
        html("i", "", undefined, row).style.background = item.colorOf?.(value) ?? item.color;
        html("strong", "", euro.format(value), row);
        html("span", "", item.name, row);
      }
      if (config.total) {
        const total = series.reduce((sum, item) => sum + item.values[active], 0);
        const row = html("div", "chart-tooltip-row total", undefined, tooltip);
        html("strong", "", euro.format(total), row);
        html("span", "", "zusammen", row);
      }
      tooltip.hidden = false;
      const half = tooltip.offsetWidth / 2;
      const beside = frame.center(active) + (frame.center(active) > frame.width / 2 ? -1 : 1) * (half + Math.min(frame.slot / 2, 40) + 8);
      tooltip.style.left = `${Math.max(half, Math.min(frame.width - half, beside))}px`;
    }

    function clear() {
      active = -1;
      tooltip.hidden = true;
      marker?.setAttribute("visibility", "hidden");
    }

    const point = (event) => {
      const x = event.clientX - plot.getBoundingClientRect().left - MARGIN.left;
      select(Math.floor(x / frame.slot));
    };
    plot.addEventListener("pointermove", point);
    plot.addEventListener("pointerdown", point);
    plot.addEventListener("pointerleave", clear);
    plot.addEventListener("blur", clear);
    plot.addEventListener("keydown", (event) => {
      const target = { ArrowRight: active + 1, ArrowLeft: active < 0 ? titles.length - 1 : active - 1, Home: 0, End: titles.length - 1 }[event.key];
      if (event.key === "Escape") clear();
      if (target === undefined) return;
      event.preventDefault();
      select(target);
    });
    new ResizeObserver(render).observe(plot);
  }

  const points = data.points ?? [];
  const periods = { titles: points.map((item) => longLabel(item.key)), labels: points.map((item) => shortLabel(item.key, points.indexOf(item))), labelWidth: 46 };
  const range = (values) => [Math.min(0, ...values), Math.max(0, ...values)];

  const charts = {
    cashflow(host) {
      const series = [
        { name: "Einkommen", color: "var(--chart-context)", values: points.map((item) => item.income) },
        { name: "Ausgaben", color: "var(--brand)", values: points.map((item) => item.expenses) },
      ];
      chart(host, {
        ...periods, series, domain: range(series.flatMap((item) => item.values)),
        draw({ root, slot, center, y }) {
          const width = Math.max(1, Math.min(24, slot * 0.36));
          series.forEach((item, position) => item.values.forEach((value, index) => {
            if (value) svg("path", { d: bar(center(index) + (position ? 1 : -1 - width), y(0), width, y(value)), style: `fill:${item.color}` }, root);
          }));
        },
      });
    },
    surplus(host) {
      const colorOf = (value) => value < 0 ? "var(--danger-fill)" : "var(--brand)";
      const series = [{ name: "übrig", color: "var(--brand)", colorOf, values: points.map((item) => item.surplus) }];
      chart(host, {
        ...periods, series, domain: range(series[0].values),
        draw({ root, slot, center, y }) {
          const width = Math.max(1, Math.min(24, slot * 0.6));
          series[0].values.forEach((value, index) => {
            if (value) svg("path", { d: bar(center(index) - width / 2, y(0), width, y(value)), style: `fill:${colorOf(value)}` }, root);
          });
        },
      });
    },
    categories(host) {
      const series = data.series.map((item) => ({ name: item.name, values: item.values, color: item.slot ? `var(--chart-${item.slot})` : "var(--chart-context)" }));
      const totals = points.map((_, index) => series.reduce((sum, item) => sum + item.values[index], 0));
      chart(host, {
        ...periods, series, domain: range(totals), hideZero: true, total: series.length > 1,
        draw({ root, slot, center, y }) {
          const width = Math.max(1, Math.min(24, slot * 0.6));
          points.forEach((_, index) => {
            const parts = series.filter((item) => item.values[index] > 0);
            let sum = 0;
            parts.forEach((item, position) => {
              const base = y(sum) - (position ? 2 : 0);
              sum += item.values[index];
              const end = Math.min(y(sum), base - 0.5);
              const x = center(index) - width / 2;
              const d = position === parts.length - 1 ? bar(x, base, width, end) : `M${x},${base}V${end}H${x + width}V${base}Z`;
              svg("path", { d, style: `fill:${item.color}` }, root);
            });
          });
        },
      });
    },
    daily(host) {
      const month = periodDate(data.month);
      const before = new Date(month.getFullYear(), month.getMonth() - 1, 1);
      const name = (date) => date.toLocaleDateString("de-DE", { month: "long", year: "numeric" });
      const series = [{ name: name(month), color: "var(--brand)", values: data.daily.current }];
      if (data.daily.previous) series.push({ name: name(before), color: "var(--chart-context)", values: data.daily.previous });
      const days = Math.max(new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate(), ...series.map((item) => item.values.length));
      const numbers = Array.from({ length: days }, (_, index) => `${index + 1}.`);
      chart(host, {
        titles: numbers.map((day) => `Bis zum ${day}`), labels: numbers, labelWidth: 34, lines: true,
        series, domain: range(series.flatMap((item) => item.values)),
        draw({ root, center, y }) {
          for (const item of [...series].reverse()) {
            const path = item.values.map((value, index) => `${index ? "L" : "M"}${center(index)},${y(value)}`).join("");
            const last = item.values.length - 1;
            if (item === series[0]) svg("path", { d: `${path}V${y(0)}H${center(0)}Z`, style: `fill:${item.color};opacity:.1` }, root);
            svg("path", { d: path, class: "chart-line", style: `stroke:${item.color}` }, root);
            svg("circle", { cx: center(last), cy: y(item.values[last]), r: 5, class: "chart-dot", style: `fill:${item.color}` }, root);
          }
        },
      });
    },
  };

  for (const host of document.querySelectorAll("[data-chart]")) charts[host.dataset.chart](host);
})();
