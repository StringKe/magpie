let picking = null;

export function startLoginPicks(id) {
  if (editing !== id || picking?.editor === draft) return;
  picking = { editor: draft, selected: new Set(), query: "", filter: "", failures: [], busy: false, focus: true };
  renderProviders();
}

window.drawLoginPicks = function (list, p, logins, signedOut, isOn) {
  if (!picking) return false;
  if (picking.editor !== draft) {
    picking = null;
    return false;
  }
  const pick = picking;
  const rows = logins.map((l) => {
    const name = accountShownOf(p, l.user), user = accountUserOf(p, l.user) || l.user;
    const filter = signedOut(l) ? "out" : isOn(l) ? "" : "off";
    return { id: l.user, name, user, filter, active: l.active };
  });
  const available = new Set(rows.map((row) => row.id));
  for (const id of pick.selected) if (!available.has(id)) pick.selected.delete(id);

  const tools = el("div", "login-pick-tools");
  const query = input(pick.query, t("Find an account"), "search");
  query.setAttribute("aria-label", t("Find an account"));
  const filter = el("select");
  filter.setAttribute("aria-label", t("Account status"));
  const statuses = [["", "All accounts"], ["off", "Switched off"], ["out", "Sign-in required"]];
  for (const [value, label] of statuses) filter.append(Object.assign(el("option", "", t(label)), { value }));
  filter.value = pick.filter;
  const bar = el("div", "login-pick-tools login-pick-actions");
  const all = Object.assign(el("input"), { type: "checkbox" });
  const allLabel = el("label", "login-pick-all");
  allLabel.append(all, el("span", "", t("Select all shown")));
  const count = el("span", "note login-pick-count");
  count.setAttribute("role", "status");
  const remove = Object.assign(el("button", "text danger", t("Remove")), { type: "button" });
  const done = Object.assign(el("button", "text", t("Done")), { type: "button" });
  const found = el("div", "login-pick-rows");
  const failures = el("ul", "login-pick-errors");
  if (pick.failures.length) failures.setAttribute("role", "alert");
  for (const failure of pick.failures) failures.append(el("li", "", removalFailure(failure)));
  tools.append(query, filter);
  bar.append(allLabel, count, el("span", "grow"), remove, done);
  list.append(tools, bar, failures, found);

  let shown = [], checks = new Map();
  const sync = () => {
    const n = shown.filter((row) => pick.selected.has(row.id)).length;
    all.checked = n > 0 && n === shown.length;
    all.indeterminate = n > 0 && n < shown.length;
    all.disabled = pick.busy || !shown.length;
    remove.disabled = pick.busy || !pick.selected.size;
    query.disabled = filter.disabled = done.disabled = pick.busy;
    count.textContent = t("{n} selected", { n: pick.selected.size });
    for (const [id, cb] of checks) {
      cb.checked = pick.selected.has(id);
      cb.disabled = pick.busy;
    }
  };
  const draw = () => {
    const words = pick.query.trim().toLowerCase().split(/\s+/).filter(Boolean);
    shown = rows.filter(({ name, user, id, filter }) =>
      (!pick.filter || filter === pick.filter) && words.every((w) => `${name} ${user} ${id}`.toLowerCase().includes(w)));
    checks = new Map();
    found.replaceChildren();
    for (const row of shown) {
      const lab = el("label", "acc login-pick-row");
      const cb = Object.assign(el("input"), { type: "checkbox" });
      checks.set(row.id, cb);
      cb.onchange = () => {
        cb.checked ? pick.selected.add(row.id) : pick.selected.delete(row.id);
        sync();
      };
      const who = el("span", "login-pick-who");
      who.append(el("span", "n", row.name));
      if (row.name !== row.user) who.append(el("span", "note", row.user));
      const status = row.filter ? statuses.find(([id]) => id === row.filter)[1] : row.active ? "First" : "";
      lab.append(cb, who);
      if (status) lab.append(el("span", "note", t(status)));
      found.append(lab);
    }
    if (!shown.length) found.append(el("div", "hint login-pick-none", t("No account matches")));
    sync();
  };
  query.oninput = () => { pick.query = query.value; draw(); };
  filter.onchange = () => { pick.filter = filter.value; draw(); };
  all.onchange = () => {
    for (const row of shown) all.checked ? pick.selected.add(row.id) : pick.selected.delete(row.id);
    sync();
  };
  const close = () => {
    picking = null;
    renderProviders();
    document.querySelector(".editor .login-pick-start")?.focus(NO_SCROLL);
  };
  done.onclick = close;
  list.onkeydown = query.onkeydown = (event) => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    event.stopPropagation();
    if (!pick.busy) close();
  };
  remove.onclick = () => removePickedLogins(p, pick, rows.filter((row) => pick.selected.has(row.id)), list, sync);
  if (pick.busy) list.setAttribute("aria-busy", "true");
  draw();
  if (pick.focus) {
    pick.focus = false;
    queueMicrotask(() => query.isConnected && query.focus(NO_SCROLL));
  }
  return true;
};

function removalFailure({ name, error }) {
  return t("{name} wasn't removed: {error}", { name, error: t(error) });
}

async function removePickedLogins(p, pick, rows, list, sync) {
  if (pick.busy || !rows.length) return;
  const names = el("ul", "confirm-names");
  for (const row of rows) names.append(el("li", "", row.name === row.user ? row.name : `${row.name} (${row.user})`));
  const title = rows.length === 1 ? t("Remove {name}?", { name: rows[0].name }) : t("Remove {n} accounts?", { n: rows.length });
  const message = document.createDocumentFragment();
  message.append(t("These accounts will be removed from magpie."));
  const agent = p.account.agent;
  if ((agent === "claude" || agent === "codex") && rows.some((row) => row.active)) {
    message.append(" ", t("Removing the current account may switch the app to another account or sign it out."));
  }
  message.append(names);
  if (!await confirmAction(title, message, t("Remove"))) return;
  if (picking !== pick || draft !== pick.editor) return;
  pick.busy = true;
  list.setAttribute("aria-busy", "true");
  if (list.isConnected) sync();
  else renderProviders();

  let reply;
  try {
    reply = await api("login/forget-many", { agent, users: rows.map((row) => row.id) });
  } catch (e) {
    pick.busy = false;
    // A lost reply can follow a completed removal.
    try { providers = await api("providers"); } catch { /* keep the last list */ }
    renderProviders();
    statusErr(e);
    return;
  }
  providers = reply.providers;
  const rowById = new Map(rows.map((r) => [r.id.toLowerCase(), r]));
  const failures = reply.results.filter((r) => r.error).map((r) => ({
    ...r, name: rowById.get(r.user.toLowerCase())?.name || r.user,
  }));
  const n = reply.results.length - failures.length;
  if (picking === pick && draft === pick.editor) {
    pick.busy = false;
    pick.failures = failures;
    pick.selected = new Set(failures.map((r) => r.user));
    pick.focus = true;
    if (!failures.length) picking = null;
    if (!providers.providers.some((item) => item.id === p.id)) {
      editing = draft = picking = null;
    }
  }
  renderProviders();
  if (draft === pick.editor && picking !== pick) document.querySelector(".editor .login-pick-start")?.focus(NO_SCROLL);
  if (failures.length && picking !== pick) status(failures.map(removalFailure).join(" · "), "warn");
  else if (n) saidMoved(t(n === 1 ? "1 account removed" : "{n} accounts removed", { n }));
  try { state = await api("state"); renderAgents(); } catch (e) { statusErr(e); }
}
