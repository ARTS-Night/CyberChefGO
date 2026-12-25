import { ApiError, deleteUpload, fetchMeta, fetchOutputBlob, messageOf, outputUrl, postBake, uploadFile, } from "./api.js";
import { defaultArgs, encodeText, escapeHexPreview, parseRecipe, reorder, serializeRecipe, toggleBreakpoint, toggleDisabled, } from "./model.js";
import { btn, clearChildren, el, formatBytes, makeIngredientControl } from "./ui.js";
const STORAGE = {
    favourites: "cyberchefgo.favourites",
    recipes: "cyberchefgo.recipes",
    layout: "cyberchefgo.layout",
};
const HEX_DISPLAY_BYTES = 16 * 1024;
const TEXT_DISPLAY_CHARS = 64 * 1024;
const OP_DROP_TYPE = "application/x-cyberchefgo-op";
const STEP_DROP_TYPE = "application/x-cyberchefgo-step";
function byId(id) {
    const node = document.getElementById(id);
    if (!node)
        throw new Error(`Missing element #${id}`);
    return node;
}
const dom = {
    workspace: byId("workspace"),
    headerVersion: byId("header-version"),
    headerStatus: byId("header-status"),
    headerInputSize: byId("header-input-size"),
    headerOutputSize: byId("header-output-size"),
    optionsMenu: byId("options-menu"),
    optTheme: byId("opt-theme"),
    optEncoding: byId("opt-encoding"),
    optPreview: byId("opt-preview"),
    optWrap: byId("opt-wrap"),
    aboutBtn: byId("about-btn"),
    operations: byId("operations"),
    opCount: byId("op-count"),
    opSearch: byId("op-search"),
    searchClear: byId("search-clear"),
    categories: byId("categories"),
    opDescription: byId("op-description"),
    recipe: byId("recipe"),
    hideArgs: byId("hide-args"),
    saveRecipe: byId("save-recipe"),
    loadRecipe: byId("load-recipe"),
    clearRecipe: byId("clear-recipe"),
    recList: byId("rec-list"),
    stepBtn: byId("step-btn"),
    bakeBtn: byId("bake-btn"),
    autoBake: byId("auto-bake"),
    bakeStatus: byId("bake-status"),
    recipeError: byId("recipe-error"),
    io: byId("io"),
    input: byId("input"),
    inputBody: byId("input-body"),
    inputMedia: byId("input-media"),
    loadFileBtn: byId("load-file-btn"),
    fileInput: byId("file-input"),
    clearInputBtn: byId("clear-input-btn"),
    inputModeText: byId("input-mode-text"),
    inputModeHex: byId("input-mode-hex"),
    inputSize: byId("input-size"),
    inputText: byId("input-text"),
    inputHex: byId("input-hex"),
    inputError: byId("input-error"),
    dropOverlay: byId("drop-overlay"),
    output: byId("output"),
    saveOutput: byId("save-output"),
    copyOutput: byId("copy-output"),
    outputToInput: byId("output-to-input"),
    maximizeOutput: byId("maximize-output"),
    outputModeText: byId("output-mode-text"),
    outputModeHex: byId("output-mode-hex"),
    outputModeHtml: byId("output-mode-html"),
    outputHtml: byId("output-html"),
    outputSize: byId("output-size"),
    outputStatus: byId("output-status"),
    outputText: byId("output-text"),
    outputHex: byId("output-hex"),
    outputNotice: byId("output-notice"),
    outputError: byId("output-error"),
    recipeDialog: byId("recipe-dialog"),
    recipeDialogClose: byId("recipe-dialog-close"),
    savedRecipes: byId("saved-recipes"),
    savedLoad: byId("saved-load"),
    savedDelete: byId("saved-delete"),
    saveName: byId("save-name"),
    savedSave: byId("saved-save"),
    recipeJson: byId("recipe-json"),
    recipeExport: byId("recipe-export"),
    recipeImport: byId("recipe-import"),
    recipeMsg: byId("recipe-msg"),
    aboutDialog: byId("about-dialog"),
    aboutDialogClose: byId("about-dialog-close"),
    aboutBody: byId("about-body"),
};
const state = {
    meta: null,
    ops: [],
    opById: new Map(),
    categories: [],
    favourites: new Set(),
    openCategories: new Set(),
    steps: [],
    selectedOpId: null,
    selectedStep: -1,
    encoding: "utf-8",
    wordWrap: true,
    previewBytes: 262144,
    autoBake: true,
    hideArgs: false,
    inputMode: "text",
    outputMode: "text",
    uploaded: null,
    inputHexBytes: null,
    jobId: 0,
    inflight: null,
    bakeTimer: null,
    latest: null,
    maximized: false,
    dragKind: null,
    dragOpId: null,
    dragStep: -1,
    fileLoadToken: 0,
};
let layout = loadStored(STORAGE.layout, { ops: Math.round(window.innerWidth * 0.19), io: Math.round(window.innerWidth * 0.50), input: -1 });
function loadStored(key, fallback) {
    try {
        const raw = localStorage.getItem(key);
        if (!raw)
            return fallback;
        return JSON.parse(raw);
    }
    catch {
        return fallback;
    }
}
function store(key, value) {
    try {
        localStorage.setItem(key, JSON.stringify(value));
    }
    catch {
    }
}
function clamp(value, low, high) {
    return Math.max(low, Math.min(value, high));
}
function setStatus(message, kind = "normal") {
    dom.headerStatus.textContent = message;
    dom.bakeStatus.textContent = message;
    dom.outputStatus.textContent = message;
    dom.outputStatus.dataset.kind = kind;
    dom.headerStatus.classList.toggle("bad-error", kind === "error");
    dom.headerStatus.classList.toggle("bad-warn", kind === "warn");
    dom.headerStatus.classList.toggle("bad-ok", kind === "ok");
}
function showRecipeError(message) {
    dom.recipeError.textContent = message;
    dom.recipeError.hidden = false;
    setStatus(message, "error");
}
function showOutputError(message) {
    dom.outputError.textContent = message;
    dom.outputError.hidden = false;
    setStatus(message, "error");
}
function clearRecipeError() {
    dom.recipeError.textContent = "";
    dom.recipeError.hidden = true;
}
function utf8Length(text) {
    let bytes = 0;
    for (let i = 0; i < text.length; i++) {
        const code = text.charCodeAt(i);
        if (code < 0x80)
            bytes += 1;
        else if (code < 0x800)
            bytes += 2;
        else if (code >= 0xd800 && code <= 0xdfff && i + 1 < text.length) {
            const low = text.charCodeAt(i + 1);
            bytes += low >= 0xdc00 && low <= 0xdfff ? 4 : 3;
            if (low >= 0xdc00 && low <= 0xdfff)
                i++;
        }
        else
            bytes += 3;
    }
    return bytes;
}
function currentInputSize() {
    return state.uploaded
        ? state.uploaded.size
        : state.encoding === "utf-8" ? utf8Length(dom.inputText.value) : dom.inputText.value.length;
}
function updateInputBadge() {
    const size = currentInputSize();
    dom.inputSize.textContent = state.uploaded
        ? `${formatBytes(size)} · ${state.uploaded.name}`
        : formatBytes(size);
    dom.headerInputSize.textContent = `in ${formatBytes(size)}`;
}
function isSubsequence(haystack, needle) {
    let index = 0;
    for (const char of haystack) {
        if (char === needle[index])
            index++;
        if (index === needle.length)
            return true;
    }
    return false;
}
function matchingOperations(query) {
    const tokens = query.toLowerCase().split(/\s+/).filter(Boolean);
    if (tokens.length === 0)
        return state.ops;
    const nameQuery = tokens.join(" ");
    return state.ops
        .filter((op) => {
        const hay = `${op.name} ${op.description}`.toLowerCase();
        return tokens.every((token) => hay.includes(token) || isSubsequence(hay, token));
    })
        .sort((a, b) => {
        const rank = (op) => {
            const name = op.name.toLowerCase();
            if (name === nameQuery)
                return 0;
            if (name.startsWith(nameQuery))
                return 1;
            if (name.includes(nameQuery))
                return 2;
            if (tokens.some((token) => name.includes(token)))
                return 3;
            return 4;
        };
        return rank(a) - rank(b) || a.name.localeCompare(b.name);
    });
}
function opRow(op) {
    const row = el("div", `op-row${op.supported ? "" : " unsupported"}`);
    row.draggable = true;
    row.tabIndex = 0;
    row.dataset.opId = op.id;
    row.setAttribute("role", "listitem");
    if (state.selectedOpId === op.id)
        row.classList.add("selected");
    const starred = state.favourites.has(op.id);
    const star = el("button", `op-star${starred ? " on" : ""}`, starred ? "★" : "☆");
    star.type = "button";
    star.title = starred ? "Remove from Favourites" : "Add to Favourites";
    star.addEventListener("click", (event) => {
        event.stopPropagation();
        if (state.favourites.has(op.id))
            state.favourites.delete(op.id);
        else
            state.favourites.add(op.id);
        store(STORAGE.favourites, [...state.favourites]);
        renderOperations();
    });
    const add = el("button", "op-star", "+");
    add.type = "button";
    add.title = "Add to recipe";
    add.addEventListener("click", (event) => {
        event.stopPropagation();
        addOperation(op.id);
    });
    row.append(star, add, el("span", "op-name", op.name));
    if (!op.supported)
        row.append(el("span", "tag unsupported", "unsupported / 未実装"));
    else if (op.flowControl)
        row.append(el("span", "tag flow", "flow"));
    row.addEventListener("click", () => selectOperation(op.id));
    row.addEventListener("dblclick", () => addOperation(op.id));
    row.addEventListener("keydown", (event) => {
        if (event.key === "Enter") {
            event.preventDefault();
            addOperation(op.id);
        }
    });
    row.addEventListener("dragstart", (event) => {
        if (!event.dataTransfer)
            return;
        event.dataTransfer.setData(OP_DROP_TYPE, op.id);
        event.dataTransfer.setData("text/plain", op.name);
        event.dataTransfer.effectAllowed = "copy";
        state.dragKind = "op";
        state.dragOpId = op.id;
    });
    row.addEventListener("dragend", () => {
        state.dragKind = null;
        state.dragOpId = null;
        clearDropIndicator();
    });
    return row;
}
function categorySection(name, ops, defaultOpen) {
    const section = el("details", "category");
    const open = defaultOpen || state.openCategories.has(name);
    section.open = open;
    if (open)
        state.openCategories.add(name);
    section.addEventListener("toggle", () => {
        if (section.open)
            state.openCategories.add(name);
        else
            state.openCategories.delete(name);
    });
    const summary = el("summary");
    summary.append(document.createTextNode(name), el("span", "cat-count", String(ops.length)));
    const body = el("div", "category-body");
    if (ops.length === 0) {
        body.append(el("div", "empty-hint", "Star an operation to show it here."));
    }
    else {
        const visible = ops.slice(0, 250);
        for (const op of visible)
            body.append(opRow(op));
        if (ops.length > visible.length) {
            body.append(el("div", "empty-hint", `${ops.length - visible.length} more — use search to narrow the list.`));
        }
    }
    section.append(summary, body);
    return section;
}
function renderOperations() {
    clearChildren(dom.categories);
    const query = dom.opSearch.value.trim();
    if (query) {
        const results = matchingOperations(query);
        if (!results.some((op) => op.id === state.selectedOpId)) {
            state.selectedOpId = results[0]?.id ?? null;
        }
        dom.categories.append(categorySection(`Search results (${results.length})`, results, true));
        renderDescription();
        if (results.length === 0) {
            dom.categories.append(el("div", "empty-hint", "No operation matches the search."));
        }
    }
    else {
        const favourites = state.ops.filter((op) => state.favourites.has(op.id));
        dom.categories.append(categorySection("Favourites", favourites, true));
        for (const category of state.categories) {
            const ops = state.ops.filter((op) => op.category === category);
            if (ops.length)
                dom.categories.append(categorySection(category, ops, false));
        }
    }
    const supported = state.ops.filter((op) => op.supported).length;
    dom.opCount.textContent = `${supported}/${state.ops.length}`;
}
function selectOperation(id) {
    state.selectedOpId = id;
    for (const row of dom.categories.querySelectorAll(".op-row")) {
        row.classList.toggle("selected", row.dataset.opId === id);
    }
    renderDescription();
}
function renderDescription() {
    clearChildren(dom.opDescription);
    const op = state.selectedOpId ? state.opById.get(state.selectedOpId) : undefined;
    if (!op) {
        dom.opDescription.append(el("div", "muted", "Select an operation to see its description and arguments."));
        return;
    }
    const titleRow = el("div", "desc-title");
    titleRow.append(document.createTextNode(op.name));
    if (!op.supported)
        titleRow.append(document.createTextNode("  "), el("span", "tag unsupported", "unsupported / 未実装"));
    else if (op.flowControl)
        titleRow.append(document.createTextNode("  "), el("span", "tag flow", "flow control"));
    dom.opDescription.append(titleRow);
    dom.opDescription.append(el("div", "desc-text", op.description || "(no description provided)"));
    const metaRow = el("div", "desc-meta");
    metaRow.append(el("span", "tag", `category: ${op.category}`), el("span", "tag", `in: ${op.inputType || "byte[]"}`), el("span", "tag", `out: ${op.outputType || "byte[]"}`), el("span", "tag mode", `mode: ${op.mode || "stream"}`));
    dom.opDescription.append(metaRow);
    if (op.ingredients.length > 0) {
        dom.opDescription.append(el("div", "desc-section-title", "Ingredients"));
        const table = el("table", "desc-table");
        const thead = el("thead");
        const headRow = el("tr");
        for (const label of ["Name", "Type", "Default", "Values / hint"]) {
            const th = el("th", undefined, label);
            headRow.append(th);
        }
        thead.append(headRow);
        const tbody = el("tbody");
        for (const ing of op.ingredients) {
            const tr = el("tr");
            tr.append(el("td", undefined, ing.name));
            tr.append(el("td", undefined, ing.type));
            tr.append(el("td", undefined, shortValue(ing.value)));
            const detail = ing.options && ing.options.length
                ? ing.options.join(", ")
                : ing.hint || "";
            tr.append(el("td", undefined, detail));
            tbody.append(tr);
        }
        table.append(thead, tbody);
        dom.opDescription.append(table);
    }
}
function shortValue(value) {
    if (value === undefined || value === null)
        return "-";
    if (typeof value === "object") {
        try {
            return JSON.stringify(value);
        }
        catch {
            return String(value);
        }
    }
    return String(value);
}
function addOperation(id, index) {
    const op = state.opById.get(id);
    if (!op) {
        showRecipeError(`Unknown operation: ${id}`);
        return;
    }
    if (!op.supported) {
        showRecipeError(`${op.name} is unsupported / 未実装 and cannot be added to the recipe.`);
        return;
    }
    clearRecipeError();
    const step = { id: op.id, args: defaultArgs(op) };
    state.hideArgs = false;
    const at = clamp(index ?? state.steps.length, 0, state.steps.length);
    state.steps.splice(at, 0, step);
    state.selectedStep = at;
    renderRecipe();
    scheduleBake();
}
function recipeCard(step, index) {
    const op = state.opById.get(step.id);
    const name = op ? op.name : step.id;
    const card = el("div", `recipe-card${step.disabled ? " disabled" : ""}${state.selectedStep === index ? " selected" : ""}`);
    card.draggable = true;
    card.dataset.index = String(index);
    card.setAttribute("role", "listitem");
    const head = el("div", "card-head");
    const handle = el("span", "card-handle", "⠿");
    handle.title = "Drag to reorder";
    const enabled = el("input");
    enabled.type = "checkbox";
    enabled.checked = !step.disabled;
    enabled.title = "Enable / disable step";
    enabled.addEventListener("change", () => {
        state.steps[index] = toggleDisabled(state.steps[index]);
        card.classList.toggle("disabled", state.steps[index].disabled === true);
        scheduleBake();
    });
    const breakpoint = btn("●", "Breakpoint (stop before this step)", () => {
        state.steps[index] = toggleBreakpoint(state.steps[index]);
        renderRecipe();
        scheduleBake();
    }, `btn icon bp-btn${step.breakpoint ? " on" : ""}`);
    const title = el("span", "card-title", name);
    title.title = op ? op.description : "";
    const tags = el("span", "card-tags");
    if (!op || !op.supported)
        tags.append(el("span", "tag unsupported", "unsupported / 未実装"));
    else if (op.flowControl)
        tags.append(el("span", "tag flow", "flow control"));
    else
        tags.append(el("span", "tag", op.category), el("span", "tag mode", op.mode));
    const actions = el("span", "card-actions");
    actions.append(btn("↑", "Move up", () => moveStep(index, index - 1), "btn icon"), btn("↓", "Move down", () => moveStep(index, index + 1), "btn icon"), btn("⧉", "Duplicate", () => {
        const copy = { ...step, args: step.args.map((value) => value) };
        state.steps.splice(index + 1, 0, copy);
        state.selectedStep = index + 1;
        renderRecipe();
        scheduleBake();
    }, "btn icon"), btn("✕", "Remove", () => {
        state.steps.splice(index, 1);
        state.selectedStep = Math.min(index, state.steps.length - 1);
        renderRecipe();
        scheduleBake();
    }, "btn icon"));
    head.append(handle, enabled, breakpoint, title, tags, actions);
    card.append(head);
    if (op && op.ingredients.length > 0) {
        const args = el("div", "args");
        op.ingredients.forEach((ing, argIndex) => {
            args.append(makeIngredientControl(ing, step.args[argIndex], (value) => {
                state.steps[index].args[argIndex] = value;
                scheduleBake();
            }));
        });
        args.addEventListener("dragstart", (event) => event.stopPropagation());
        card.append(args);
    }
    else if (!op || !op.supported) {
        card.append(el("div", "args empty-hint", "No argument schema available for this operation."));
    }
    card.addEventListener("click", () => {
        state.selectedStep = index;
        for (const other of dom.recList.querySelectorAll(".recipe-card")) {
            other.classList.remove("selected");
        }
        card.classList.add("selected");
    });
    card.addEventListener("dragstart", (event) => {
        if (!event.dataTransfer)
            return;
        event.dataTransfer.setData(STEP_DROP_TYPE, String(index));
        event.dataTransfer.effectAllowed = "move";
        state.dragKind = "step";
        state.dragStep = index;
    });
    card.addEventListener("dragend", () => {
        state.dragKind = null;
        state.dragStep = -1;
        clearDropIndicator();
    });
    return card;
}
function moveStep(from, to) {
    state.steps = reorder(state.steps, from, to);
    state.selectedStep = clamp(to, 0, Math.max(0, state.steps.length - 1));
    renderRecipe();
    scheduleBake();
}
function renderRecipe() {
    clearChildren(dom.recList);
    if (state.steps.length === 0) {
        dom.recList.append(el("div", "empty-hint", "Drag an operation here from the left, or double-click one in the list."));
    }
    else {
        state.steps.forEach((step, index) => dom.recList.append(recipeCard(step, index)));
    }
    dom.hideArgs.textContent = state.hideArgs ? "⌄" : "⌃";
    dom.hideArgs.title = state.hideArgs ? "Show arguments" : "Hide arguments";
    dom.workspace.classList.toggle("hide-args", state.hideArgs);
}
function dropIndexAt(clientY) {
    const cards = dom.recList.querySelectorAll(".recipe-card");
    for (let i = 0; i < cards.length; i++) {
        const rect = cards[i].getBoundingClientRect();
        if (clientY < rect.top + rect.height / 2)
            return i;
    }
    return cards.length;
}
function clearDropIndicator() {
    for (const card of dom.recList.querySelectorAll(".recipe-card")) {
        card.classList.remove("drop-before", "drop-after");
    }
}
function markDropIndicator(index) {
    clearDropIndicator();
    const cards = dom.recList.querySelectorAll(".recipe-card");
    if (cards.length === 0)
        return;
    if (index >= cards.length)
        cards[cards.length - 1].classList.add("drop-after");
    else
        cards[index].classList.add("drop-before");
}
function wireRecipeDrag() {
    dom.recList.addEventListener("dragover", (event) => {
        if (!state.dragKind)
            return;
        event.preventDefault();
        if (event.dataTransfer)
            event.dataTransfer.dropEffect = state.dragKind === "op" ? "copy" : "move";
        markDropIndicator(dropIndexAt(event.clientY));
    });
    dom.recList.addEventListener("dragleave", (event) => {
        if (!dom.recList.contains(event.relatedTarget))
            clearDropIndicator();
    });
    dom.recList.addEventListener("drop", (event) => {
        event.preventDefault();
        const dropAt = dropIndexAt(event.clientY);
        const opId = event.dataTransfer?.getData(OP_DROP_TYPE) || "";
        const stepText = event.dataTransfer?.getData(STEP_DROP_TYPE) || "";
        if (opId) {
            addOperation(opId, dropAt);
        }
        else if (stepText !== "") {
            const from = Number(stepText);
            if (Number.isInteger(from) && from >= 0 && from < state.steps.length) {
                const to = dropAt > from ? dropAt - 1 : dropAt;
                state.steps = reorder(state.steps, from, to);
                state.selectedStep = clamp(to, 0, state.steps.length - 1);
                renderRecipe();
                scheduleBake();
            }
        }
        state.dragKind = null;
        state.dragOpId = null;
        state.dragStep = -1;
        clearDropIndicator();
    });
}
function buildRequest(stopAfter) {
    const request = {
        jobId: String(++state.jobId),
        source: state.uploaded
            ? { kind: "file", id: state.uploaded.id }
            : { kind: "text", text: dom.inputText.value, encoding: state.encoding },
        recipe: state.steps.map((step) => ({ ...step, args: step.args.slice() })),
        inputEncoding: state.encoding,
        previewBytes: state.previewBytes,
    };
    if (stopAfter !== undefined)
        request.stopAfter = stopAfter;
    return request;
}
function validateSteps() {
    for (const step of state.steps) {
        if (step.disabled)
            continue;
        const op = state.opById.get(step.id);
        if (!op)
            return `No metadata for operation ${step.id}. Load /api/meta first or remove the step.`;
        if (!op.supported)
            return `${op.name} is unsupported / 未実装 — remove it before baking.`;
    }
    return null;
}
function invalidateBake() {
    state.jobId++;
    state.inflight?.abort();
    state.inflight = null;
}
function autoBakePauseReason() {
    if (!dom.autoBake.checked)
        return "Auto Bake off — press Bake!";
    const limit = state.meta?.autoBakeInputLimit ?? 0;
    if (limit > 0 && currentInputSize() > limit) {
        return `Auto Bake paused: input exceeds ${formatBytes(limit)}; press Bake!`;
    }
    const manual = state.steps.find((step) => !step.disabled && state.opById.get(step.id)?.manualBake);
    if (manual) {
        return `Auto Bake paused: ${state.opById.get(manual.id)?.name ?? manual.id} uses the network; press Bake!`;
    }
    const heavy = state.steps.find((step) => !step.disabled && state.opById.get(step.id)?.mode === "materialize");
    if (heavy && currentInputSize() > 256 * 1024) {
        return `Auto Bake paused: ${state.opById.get(heavy.id)?.name ?? heavy.id} requires full input; press Bake!`;
    }
    return null;
}
function runBake(stopAfter) {
    if (state.bakeTimer !== null) {
        window.clearTimeout(state.bakeTimer);
        state.bakeTimer = null;
    }
    invalidateBake();
    const problem = validateSteps();
    if (problem) {
        showRecipeError(problem);
        return;
    }
    clearRecipeError();
    const request = buildRequest(stopAfter);
    const controller = new AbortController();
    state.inflight = controller;
    const jobId = state.jobId;
    setStatus(stopAfter === undefined ? "Baking…" : "Stepping…");
    postBake(request, controller.signal)
        .then((response) => {
        if (jobId !== state.jobId)
            return;
        if (!response.ok || response.error) {
            showOutputError(response.error || "Bake failed");
            return;
        }
        showOutput(response);
        const pauseReason = autoBakePauseReason();
        const done = stopAfter === undefined ? "Baked" : "Stepped";
        setStatus(pauseReason ? `${done} · ${pauseReason}` : done, pauseReason ? "warn" : "ok");
    })
        .catch((error) => {
        if (jobId !== state.jobId)
            return;
        if (error instanceof DOMException && error.name === "AbortError")
            return;
        showOutputError(messageOf(error));
    })
        .finally(() => {
        if (jobId === state.jobId)
            state.inflight = null;
    });
}
function scheduleBake() {
    invalidateBake();
    if (state.bakeTimer !== null) {
        window.clearTimeout(state.bakeTimer);
        state.bakeTimer = null;
    }
    const pauseReason = autoBakePauseReason();
    if (pauseReason) {
        setStatus(pauseReason, "warn");
        return;
    }
    setStatus("Waiting to bake…");
    state.bakeTimer = window.setTimeout(() => {
        state.bakeTimer = null;
        runBake();
    }, 300);
}
function renderInputHex() {
    if (state.inputMode !== "hex")
        return;
    if (state.uploaded && !state.inputHexBytes) {
        dom.inputHex.textContent = "(file preview loading…)";
        return;
    }
    const bytes = state.uploaded
        ? state.inputHexBytes ?? new Uint8Array(0)
        : encodeText(dom.inputText.value, state.encoding);
    dom.inputHex.textContent = bytes.length === 0 ? "(empty)" : escapeHexPreview(bytes, HEX_DISPLAY_BYTES);
}
function applyViewModes() {
    dom.inputText.hidden = state.inputMode === "hex";
    dom.inputHex.hidden = state.inputMode !== "hex";
    dom.outputText.hidden = state.outputMode !== "text";
    dom.outputHtml.hidden = state.outputMode !== "html" || (!!state.latest?.previewTruncated && !dom.outputHtml.srcdoc);
    dom.outputHex.hidden = state.outputMode !== "hex";
    dom.inputModeText.classList.toggle("active", state.inputMode === "text");
    dom.inputModeHex.classList.toggle("active", state.inputMode === "hex");
    dom.outputModeText.classList.toggle("active", state.outputMode === "text");
    dom.outputModeHex.classList.toggle("active", state.outputMode === "hex");
    dom.outputModeHtml.classList.toggle("active", state.outputMode === "html");
    if (state.inputMode === "hex")
        renderInputHex();
}
function applyWrap() {
    dom.inputText.classList.toggle("wrap", state.wordWrap);
    dom.outputText.classList.toggle("wrap", state.wordWrap);
}
function showOutput(response) {
    state.latest = response;
    const ran = response.stoppedAt > 0 ? state.steps.slice(0, response.stoppedAt) : state.steps;
    const last = ran.filter((step) => !step.disabled).pop();
    const isHTML = !!last && state.opById.get(last.id)?.outputType.toLowerCase() === "html";
    dom.outputModeHtml.hidden = !isHTML;
    state.outputMode = isHTML ? "html" : "text";
    const preview = response.preview || "";
    const csp = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; media-src data:; object-src data:; style-src 'unsafe-inline'">`;
    dom.outputHtml.srcdoc = isHTML && !response.previewTruncated ? csp + preview : "";
    if (isHTML && response.previewTruncated) {
        const gen = state.jobId;
        const id = response.outputId;
        void fetchOutputBlob(id).then(async (blob) => {
            if (state.jobId !== gen || state.latest?.outputId !== id)
                return;
            dom.outputHtml.srcdoc = csp + (await blob.text());
            applyViewModes();
        }).catch(() => {
            if (state.latest?.outputId !== id)
                return;
            dom.outputNotice.textContent = "server preview is truncated — download for full data";
            dom.outputNotice.hidden = false;
        });
    }
    const textShown = preview.length > TEXT_DISPLAY_CHARS;
    dom.outputText.textContent = textShown ? preview.slice(0, TEXT_DISPLAY_CHARS) : preview;
    dom.outputHex.textContent = escapeHexPreview(preview, HEX_DISPLAY_BYTES);
    const notes = [];
    if (textShown)
        notes.push(`text view shows the first ${TEXT_DISPLAY_CHARS.toLocaleString()} characters (Hex view shows the first ${formatBytes(HEX_DISPLAY_BYTES)})`);
    if (response.previewTruncated && !isHTML)
        notes.push("server preview is truncated — download for full data");
    dom.outputNotice.textContent = notes.join(" · ");
    dom.outputNotice.hidden = notes.length === 0;
    dom.outputError.hidden = true;
    dom.outputError.textContent = "";
    dom.outputSize.textContent = `${formatBytes(response.size)} · ${response.durationMs} ms`;
    dom.headerOutputSize.textContent = `out ${formatBytes(response.size)}`;
    dom.saveOutput.href = outputUrl(response.outputId);
    dom.saveOutput.removeAttribute("aria-disabled");
    dom.copyOutput.disabled = false;
    dom.outputToInput.disabled = false;
    applyViewModes();
}
let inputMediaUrl = null;
function clearInputMedia() {
    dom.inputMedia.hidden = true;
    clearChildren(dom.inputMedia);
    if (inputMediaUrl)
        URL.revokeObjectURL(inputMediaUrl);
    inputMediaUrl = null;
}
function clearInput() {
    clearInputMedia();
    if (state.uploaded) {
        void deleteUpload(state.uploaded.id);
        state.uploaded = null;
    }
    state.inputHexBytes = null;
    dom.inputText.value = "";
    dom.inputText.readOnly = false;
    dom.inputText.placeholder = "Type or paste input here…";
    dom.inputError.hidden = true;
    dom.inputError.textContent = "";
    updateInputBadge();
    renderInputHex();
    scheduleBake();
}
async function loadFile(file) {
    invalidateBake();
    if (state.bakeTimer !== null) {
        window.clearTimeout(state.bakeTimer);
        state.bakeTimer = null;
    }
    setStatus("Uploading…");
    const token = ++state.fileLoadToken;
    const max = state.meta?.maxUploadBytes ?? 268435456;
    if (file.size > max) {
        dom.inputError.textContent = `File is ${formatBytes(file.size)}; upload limit is ${formatBytes(max)}.`;
        dom.inputError.hidden = false;
        return;
    }
    dom.inputError.hidden = true;
    state.inputHexBytes = null;
    if (state.inputMode === "hex")
        renderInputHex();
    try {
        const previewBuffer = await file.slice(0, HEX_DISPLAY_BYTES).arrayBuffer();
        if (token !== state.fileLoadToken)
            return;
        state.inputHexBytes = new Uint8Array(previewBuffer);
        const info = await uploadFile(file);
        if (token !== state.fileLoadToken) {
            void deleteUpload(info.id);
            return;
        }
        if (state.uploaded)
            void deleteUpload(state.uploaded.id);
        state.uploaded = info;
        clearInputMedia();
        if (file.type.startsWith("image/") || file.type.startsWith("audio/") || file.type.startsWith("video/")) {
            inputMediaUrl = URL.createObjectURL(file);
            if (file.type.startsWith("image/")) {
                const image = el("img");
                image.src = inputMediaUrl;
                image.alt = file.name;
                dom.inputMedia.appendChild(image);
            }
            else {
                const media = el(file.type.startsWith("audio/") ? "audio" : "video");
                media.src = inputMediaUrl;
                media.controls = true;
                dom.inputMedia.appendChild(media);
            }
            dom.inputMedia.appendChild(btn("Remove input", "Remove input", clearInput));
            dom.inputMedia.hidden = false;
        }
        dom.inputText.value = "";
        dom.inputText.readOnly = true;
        dom.inputText.placeholder = `File loaded: ${info.name}`;
        updateInputBadge();
        renderInputHex();
        scheduleBake();
    }
    catch (error) {
        if (error instanceof DOMException && error.name === "AbortError")
            return;
        dom.inputError.textContent = `Upload failed: ${messageOf(error)}`;
        dom.inputError.hidden = false;
        setStatus("Upload failed", "error");
    }
}
function wireIO() {
    dom.loadFileBtn.addEventListener("click", () => dom.fileInput.click());
    dom.fileInput.addEventListener("change", () => {
        const file = dom.fileInput.files && dom.fileInput.files[0];
        if (file)
            void loadFile(file);
        dom.fileInput.value = "";
    });
    dom.clearInputBtn.addEventListener("click", clearInput);
    dom.inputText.addEventListener("input", () => {
        if (state.uploaded) {
            void deleteUpload(state.uploaded.id);
            state.uploaded = null;
            dom.inputText.readOnly = false;
            dom.inputText.placeholder = "Type or paste input here…";
        }
        updateInputBadge();
        renderInputHex();
        scheduleBake();
    });
    for (const eventName of ["dragenter", "dragover"]) {
        dom.inputBody.addEventListener(eventName, (event) => {
            event.preventDefault();
            if (event.dataTransfer && Array.from(event.dataTransfer.types).includes("Files")) {
                dom.dropOverlay.hidden = false;
            }
        });
    }
    dom.inputBody.addEventListener("dragleave", (event) => {
        if (!dom.inputBody.contains(event.relatedTarget))
            dom.dropOverlay.hidden = true;
    });
    dom.inputBody.addEventListener("drop", (event) => {
        event.preventDefault();
        dom.dropOverlay.hidden = true;
        const file = event.dataTransfer && event.dataTransfer.files[0];
        if (file)
            void loadFile(file);
    });
    dom.inputModeText.addEventListener("click", () => {
        state.inputMode = "text";
        applyViewModes();
    });
    dom.inputModeHex.addEventListener("click", () => {
        state.inputMode = "hex";
        applyViewModes();
    });
    dom.outputModeText.addEventListener("click", () => {
        state.outputMode = "text";
        applyViewModes();
    });
    dom.outputModeHtml.addEventListener("click", () => {
        state.outputMode = "html";
        applyViewModes();
    });
    dom.outputModeHex.addEventListener("click", () => {
        state.outputMode = "hex";
        applyViewModes();
    });
    dom.saveOutput.addEventListener("click", (event) => {
        if (!state.latest) {
            event.preventDefault();
            showOutputError("Bake first — there is no output to save.");
        }
    });
    dom.copyOutput.disabled = true;
    dom.copyOutput.addEventListener("click", () => {
        void (async () => {
            if (!state.latest)
                return;
            try {
                if (!navigator.clipboard)
                    throw new Error("Clipboard is unavailable in this context");
                const blob = await fetchOutputBlob(state.latest.outputId);
                await navigator.clipboard.writeText(await blob.text());
                setStatus("Output copied", "ok");
            }
            catch (error) {
                showOutputError(`Copy failed: ${messageOf(error)}`);
            }
        })();
    });
    dom.outputToInput.disabled = true;
    dom.outputToInput.addEventListener("click", () => {
        void (async () => {
            if (!state.latest)
                return;
            try {
                const blob = await fetchOutputBlob(state.latest.outputId);
                await loadFile(new File([blob], "cyberchefgo-output.bin", { type: "application/octet-stream" }));
                setStatus("Output loaded as input", "ok");
            }
            catch (error) {
                showOutputError(`Output→Input failed: ${messageOf(error)}`);
            }
        })();
    });
    dom.maximizeOutput.addEventListener("click", () => {
        state.maximized = !state.maximized;
        dom.workspace.classList.toggle("output-maximized", state.maximized);
        dom.maximizeOutput.textContent = state.maximized ? "▣" : "⛶";
        if (!state.maximized)
            applyLayout();
    });
}
function recipeLibrary() {
    const stored = loadStored(STORAGE.recipes, {});
    return stored && typeof stored === "object" && !Array.isArray(stored) ? stored : {};
}
function refreshSavedRecipes() {
    const library = recipeLibrary();
    clearChildren(dom.savedRecipes);
    for (const name of Object.keys(library).sort()) {
        const option = el("option", undefined, name);
        option.value = name;
        dom.savedRecipes.append(option);
    }
}
function openRecipeDialog(mode) {
    dom.recipeJson.value = serializeRecipe(state.steps);
    dom.recipeMsg.textContent = "";
    refreshSavedRecipes();
    dom.recipeDialog.showModal();
    if (mode === "load")
        dom.savedRecipes.focus();
    else
        dom.saveName.focus();
}
function applyParsedRecipe(text) {
    try {
        state.steps = parseRecipe(text);
        state.selectedStep = state.steps.length ? 0 : -1;
        clearRecipeError();
        renderRecipe();
        scheduleBake();
        return true;
    }
    catch (error) {
        showRecipeError(`Invalid recipe: ${messageOf(error)}`);
        return false;
    }
}
function wireRecipeStorage() {
    dom.hideArgs.addEventListener("click", () => {
        state.hideArgs = !state.hideArgs;
        renderRecipe();
    });
    dom.saveRecipe.addEventListener("click", () => openRecipeDialog("save"));
    dom.loadRecipe.addEventListener("click", () => openRecipeDialog("load"));
    dom.recipeDialogClose.addEventListener("click", () => dom.recipeDialog.close());
    dom.aboutDialogClose.addEventListener("click", () => dom.aboutDialog.close());
    dom.savedSave.addEventListener("click", () => {
        const name = dom.saveName.value.trim();
        if (!name) {
            dom.recipeMsg.textContent = "Enter a recipe name first.";
            return;
        }
        const library = recipeLibrary();
        library[name] = serializeRecipe(state.steps);
        store(STORAGE.recipes, library);
        refreshSavedRecipes();
        dom.savedRecipes.value = name;
        dom.recipeMsg.textContent = `Saved “${name}”.`;
        setStatus(`Recipe saved: ${name}`, "ok");
    });
    dom.savedLoad.addEventListener("click", () => {
        const name = dom.savedRecipes.value;
        const library = recipeLibrary();
        if (!name || !(name in library)) {
            dom.recipeMsg.textContent = "No saved recipe selected.";
            return;
        }
        if (applyParsedRecipe(library[name])) {
            dom.recipeJson.value = library[name];
            dom.recipeMsg.textContent = `Loaded “${name}”.`;
        }
        else {
            dom.recipeMsg.textContent = dom.recipeError.textContent || "Load failed.";
        }
    });
    dom.savedDelete.addEventListener("click", () => {
        const name = dom.savedRecipes.value;
        const library = recipeLibrary();
        if (!name || !(name in library))
            return;
        delete library[name];
        store(STORAGE.recipes, library);
        refreshSavedRecipes();
        dom.recipeMsg.textContent = `Deleted “${name}”.`;
    });
    dom.recipeExport.addEventListener("click", () => {
        dom.recipeJson.value = serializeRecipe(state.steps);
        dom.recipeMsg.textContent = "Current recipe exported as JSON.";
    });
    dom.recipeImport.addEventListener("click", () => {
        if (applyParsedRecipe(dom.recipeJson.value))
            dom.recipeMsg.textContent = "Recipe imported.";
        else
            dom.recipeMsg.textContent = dom.recipeError.textContent || "Import failed.";
    });
    dom.clearRecipe.addEventListener("click", () => {
        state.steps = [];
        state.selectedStep = -1;
        clearRecipeError();
        renderRecipe();
        scheduleBake();
    });
    dom.bakeBtn.addEventListener("click", () => runBake());
    dom.stepBtn.addEventListener("click", () => {
        if (state.steps.length === 0) {
            showRecipeError("Add a step before pressing Step.");
            return;
        }
        const selected = state.selectedStep >= 0 ? state.selectedStep : state.steps.length - 1;
        runBake(selected + 1);
    });
    dom.autoBake.addEventListener("change", () => {
        state.autoBake = dom.autoBake.checked;
        if (state.autoBake)
            scheduleBake();
        else {
            invalidateBake();
            if (state.bakeTimer !== null) {
                window.clearTimeout(state.bakeTimer);
                state.bakeTimer = null;
            }
            setStatus("Auto Bake off — press Bake!");
        }
    });
    dom.aboutBtn.addEventListener("click", () => {
        clearChildren(dom.aboutBody);
        dom.aboutBody.append(el("p", undefined, "CyberChefGO — a low-memory, CyberChef-compatible workbench. All processing runs in the local Go backend; the browser makes no external network requests."));
        dom.aboutBody.append(el("p", undefined, `Backend: ${state.meta ? state.meta.version : "unknown"}`));
        if (state.meta) {
            const list = el("ul");
            list.append(el("li", undefined, `Supported operations: ${state.ops.filter((op) => op.supported).length} of ${state.ops.length}`), el("li", undefined, `Upload limit: ${formatBytes(state.meta.maxUploadBytes)}`), el("li", undefined, `Preview bytes: ${formatBytes(state.meta.previewBytes)}`), el("li", undefined, `Auto Bake input limit: ${formatBytes(state.meta.autoBakeInputLimit)}`));
            dom.aboutBody.append(list);
        }
        dom.aboutDialog.showModal();
    });
}
function wireOptions() {
    let saved = null;
    try {
        saved = localStorage.getItem("theme");
    }
    catch {
    }
    const theme = saved === "light" || saved === "dark" ? saved : "dark";
    document.documentElement.dataset.theme = theme;
    dom.optTheme.value = theme;
    dom.optTheme.addEventListener("change", () => {
        const theme = dom.optTheme.value === "dark" ? "dark" : "light";
        document.documentElement.dataset.theme = theme;
        try {
            localStorage.setItem("theme", theme);
        }
        catch {
        }
    });
    dom.optEncoding.addEventListener("change", () => {
        state.encoding = dom.optEncoding.value;
        updateInputBadge();
        renderInputHex();
        if (!state.uploaded)
            scheduleBake();
    });
    dom.optPreview.addEventListener("change", () => {
        const value = Number(dom.optPreview.value);
        state.previewBytes = Number.isFinite(value) ? clamp(Math.round(value), 1024, 1048576) : 262144;
        dom.optPreview.value = String(state.previewBytes);
        scheduleBake();
    });
    dom.optWrap.addEventListener("change", () => {
        state.wordWrap = dom.optWrap.checked;
        applyWrap();
    });
    dom.opSearch.addEventListener("input", () => {
        state.selectedOpId = null;
        renderOperations();
    });
    dom.opSearch.addEventListener("keydown", (event) => {
        if (event.key !== "Enter" || !dom.opSearch.value.trim())
            return;
        event.preventDefault();
        const results = matchingOperations(dom.opSearch.value.trim());
        const selected = results.find((op) => op.id === state.selectedOpId) ?? results[0];
        if (selected)
            addOperation(selected.id);
    });
    dom.searchClear.addEventListener("click", () => {
        dom.opSearch.value = "";
        renderOperations();
        dom.opSearch.focus();
    });
    document.addEventListener("click", (event) => {
        if (dom.optionsMenu.open && !dom.optionsMenu.contains(event.target))
            dom.optionsMenu.open = false;
    });
}
function applyLayout() {
    const workspaceRect = dom.workspace.getBoundingClientRect();
    const ioRect = dom.io.getBoundingClientRect();
    const opsWidth = Number.isFinite(layout.ops) ? layout.ops : 320;
    const ioWidth = Number.isFinite(layout.io) ? layout.io : 470;
    layout.ops = clamp(opsWidth, 180, Math.max(180, workspaceRect.width - 420));
    layout.io = clamp(ioWidth, 260, Math.max(260, workspaceRect.width - layout.ops - 220));
    layout.input = clamp(layout.input > 0 ? layout.input : Math.round(ioRect.height / 2), 80, Math.max(80, ioRect.height - 100));
    dom.operations.style.width = `${layout.ops}px`;
    dom.io.style.width = `${layout.io}px`;
    dom.input.style.height = `${layout.input}px`;
}
function makeSplitter(node, axis, move, nudge) {
    node.addEventListener("pointerdown", (event) => {
        if (event.button !== 0)
            return;
        event.preventDefault();
        node.setPointerCapture(event.pointerId);
        node.classList.add("active");
    });
    node.addEventListener("pointermove", (event) => {
        if (!node.hasPointerCapture(event.pointerId))
            return;
        move(axis === "x" ? event.clientX : event.clientY);
    });
    const finish = (event) => {
        if (node.hasPointerCapture(event.pointerId))
            node.releasePointerCapture(event.pointerId);
        node.classList.remove("active");
        store(STORAGE.layout, layout);
    };
    node.addEventListener("pointerup", finish);
    node.addEventListener("pointercancel", finish);
    node.addEventListener("keydown", (event) => {
        const key = event.key;
        const direction = key === "ArrowLeft" || key === "ArrowUp" ? -1 : key === "ArrowRight" || key === "ArrowDown" ? 1 : 0;
        if (direction === 0)
            return;
        event.preventDefault();
        nudge(direction);
        applyLayout();
        store(STORAGE.layout, layout);
    });
}
function wireSplitters() {
    makeSplitter(byId("splitter-left"), "x", (x) => {
        layout.ops = x - dom.workspace.getBoundingClientRect().left;
        applyLayout();
    }, (direction) => { layout.ops += direction * 16; });
    makeSplitter(byId("splitter-right"), "x", (x) => {
        layout.io = dom.workspace.getBoundingClientRect().right - x;
        applyLayout();
    }, (direction) => { layout.io -= direction * 16; });
    makeSplitter(byId("splitter-io"), "y", (y) => {
        layout.input = y - dom.io.getBoundingClientRect().top;
        applyLayout();
    }, (direction) => { layout.input += direction * 16; });
    window.addEventListener("resize", applyLayout);
}
function normaliseMeta(meta) {
    const operations = (Array.isArray(meta.operations) ? meta.operations : []).map((op) => ({
        ...op,
        id: op.id || op.name,
        name: op.name || op.id,
        category: op.category || "Other",
        description: op.description || "",
        supported: op.supported === true,
        flowControl: op.flowControl === true,
        mode: op.mode || "stream",
        inputType: op.inputType || "byte[]",
        outputType: op.outputType || "byte[]",
        ingredients: Array.isArray(op.ingredients) ? op.ingredients : [],
    }));
    return { ...meta, operations };
}
function importHashRecipe() {
    const match = /(?:^#|&)recipe=([^&]*)/.exec(location.hash);
    if (!match)
        return;
    try {
        const text = decodeURIComponent(match[1]);
        state.steps = parseRecipe(text);
        state.selectedStep = state.steps.length ? 0 : -1;
        setStatus("Recipe imported from URL");
    }
    catch (error) {
        showRecipeError(`Invalid #recipe in URL: ${messageOf(error)}`);
    }
}
async function loadMeta() {
    try {
        const meta = normaliseMeta(await fetchMeta());
        state.meta = meta;
        state.ops = meta.operations;
        state.opById = new Map(meta.operations.map((op) => [op.id, op]));
        const categories = [];
        for (const op of meta.operations) {
            if (!categories.includes(op.category))
                categories.push(op.category);
        }
        state.categories = categories;
        state.previewBytes = meta.previewBytes > 0
            ? clamp(Math.round(meta.previewBytes), 1024, 1048576)
            : state.previewBytes;
        dom.optPreview.value = String(state.previewBytes);
        dom.headerVersion.textContent = meta.version.startsWith("v") ? meta.version : `v${meta.version}`;
        renderOperations();
        renderRecipe();
        setStatus("Ready");
    }
    catch (error) {
        const detail = error instanceof ApiError ? error.message : messageOf(error);
        dom.headerVersion.textContent = "offline";
        setStatus("meta unavailable", "error");
        showRecipeError(`Cannot load /api/meta: ${detail}`);
    }
}
function boot() {
    state.favourites = new Set(loadStored(STORAGE.favourites, ["To_Base64", "From_Base64", "To_Hex", "From_Hex", "To_Hexdump", "From_Hexdump", "URL_Decode", "Regular_expression", "Entropy", "Fork", "Magic"]));
    state.wordWrap = dom.optWrap.checked;
    state.autoBake = dom.autoBake.checked;
    state.encoding = dom.optEncoding.value;
    wireOptions();
    wireIO();
    wireRecipeStorage();
    wireRecipeDrag();
    wireSplitters();
    applyLayout();
    applyWrap();
    applyViewModes();
    updateInputBadge();
    renderRecipe();
    importHashRecipe();
    renderRecipe();
    void loadMeta();
}
boot();
