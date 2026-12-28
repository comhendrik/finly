"use strict";

// Adds and removes rows in the settings. Existing entries are only marked, so
// that saving the form deletes them.
document.addEventListener("click", (event) => {
  const add = event.target.closest("[data-add]");
  if (add) {
    const kind = add.dataset.add;
    const lists = { fixed: "fixed-cost-list", budget: "budget-list", mapping: "api-mapping-list" };
    const list = document.getElementById(lists[kind]);
    list.querySelector(".empty-small")?.remove();
    list.appendChild(document.getElementById(`new-${kind}-template`).content.cloneNode(true));
    lucide.createIcons();
    return;
  }
  const row = event.target.closest("[data-remove]")?.closest(".settings-edit-row");
  if (!row) return;
  const flag = row.querySelector(".delete-flag");
  if (flag) {
    flag.checked = true;
    row.classList.add("marked-delete");
  } else {
    row.remove();
  }
});

// Shows the forms that edit the expenses of the overview.
const editMode = document.querySelector("[data-edit-mode-toggle]");
editMode?.addEventListener("click", () => {
  const active = editMode.closest(".content").classList.toggle("edit-mode");
  editMode.setAttribute("aria-pressed", String(active));
  editMode.querySelector("span").textContent = active ? "Fertig" : "Bearbeiten";
});

// Shows the month or year field that belongs to the period of the statistics.
const period = document.getElementById("analytics-period");
if (period) {
  const update = () => {
    document.querySelector(".analytics-month").hidden = period.value !== "month";
    document.querySelector(".analytics-year").hidden = period.value !== "year";
  };
  period.addEventListener("change", update);
  update();
}

lucide.createIcons();
