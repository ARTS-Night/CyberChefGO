export function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className)
        node.className = className;
    if (text !== undefined)
        node.textContent = text;
    return node;
}
export function btn(label, title, onClick, className = "btn") {
    const node = el("button", className, label);
    node.type = "button";
    node.title = title;
    node.addEventListener("click", onClick);
    return node;
}
export function clearChildren(node) {
    while (node.firstChild)
        node.removeChild(node.firstChild);
}
export function formatBytes(count) {
    if (!Number.isFinite(count) || count < 0)
        return "? B";
    if (count < 1024)
        return `${Math.round(count)} B`;
    const units = ["KiB", "MiB", "GiB", "TiB"];
    let value = count / 1024;
    let index = 0;
    while (value >= 1024 && index < units.length - 1) {
        value /= 1024;
        index++;
    }
    return `${value.toFixed(value < 10 ? 1 : 0)} ${units[index]}`;
}
function stringifyValue(value) {
    if (value === undefined || value === null)
        return "";
    if (typeof value === "string")
        return value;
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
export function makeIngredientControl(ing, rawValue, onChange) {
    const row = el("div", "arg-row");
    const label = el("span", "arg-label", ing.name || "(unnamed)");
    label.title = ing.hint || ing.type;
    const control = el("div", "arg-control");
    row.append(label, control);
    switch (ing.type) {
        case "boolean": {
            const box = el("input");
            box.type = "checkbox";
            box.checked = rawValue === true || rawValue === "true";
            box.addEventListener("change", () => onChange(box.checked));
            control.append(box);
            break;
        }
        case "number": {
            const input = el("input");
            input.type = "number";
            input.value = stringifyValue(rawValue ?? ing.min ?? 0);
            if (typeof ing.min === "number")
                input.min = String(ing.min);
            if (typeof ing.max === "number")
                input.max = String(ing.max);
            input.addEventListener("input", () => onChange(Number(input.value)));
            control.append(input);
            break;
        }
        case "option": {
            const select = el("select");
            const options = ing.options || [];
            for (const option of options) {
                const item = el("option", undefined, option);
                item.value = option;
                select.append(item);
            }
            const current = stringifyValue(rawValue);
            if (current && !options.includes(current)) {
                const item = el("option", undefined, current);
                item.value = current;
                select.append(item);
            }
            if (current && options.includes(current))
                select.value = current;
            select.addEventListener("change", () => onChange(select.value));
            control.append(select);
            break;
        }
        case "toggleString": {
            const select = el("select", "toggle-option");
            const options = ing.options || [];
            for (const option of options) {
                const item = el("option", undefined, option);
                item.value = option;
                select.append(item);
            }
            const obj = rawValue !== null && typeof rawValue === "object" && !Array.isArray(rawValue)
                ? rawValue
                : {};
            const currentOption = typeof obj.option === "string" ? obj.option : options[0] || "";
            const currentString = typeof obj.string === "string"
                ? obj.string
                : typeof rawValue === "string" ? rawValue : "";
            if (currentOption && !options.includes(currentOption)) {
                const item = el("option", undefined, currentOption);
                item.value = currentOption;
                select.append(item);
            }
            select.value = currentOption;
            const text = el("input");
            text.type = "text";
            text.value = currentString;
            text.placeholder = "value";
            const emit = () => onChange({ option: select.value, string: text.value });
            select.addEventListener("change", emit);
            text.addEventListener("input", emit);
            control.append(select, text);
            break;
        }
        case "text":
        case "binaryString":
        case "structured": {
            const area = el("textarea");
            area.rows = 2;
            area.spellcheck = false;
            const isStructured = ing.type === "structured";
            area.value = isStructured && rawValue !== null && typeof rawValue === "object"
                ? stringifyValue(rawValue)
                : stringifyValue(rawValue);
            const warning = el("span", "arg-warning");
            warning.hidden = true;
            area.addEventListener("input", () => {
                if (isStructured && area.value.trim() !== "") {
                    try {
                        onChange(JSON.parse(area.value));
                        warning.hidden = true;
                    }
                    catch {
                        onChange(area.value);
                        warning.textContent = "invalid JSON";
                        warning.hidden = false;
                    }
                }
                else {
                    onChange(area.value);
                    warning.hidden = true;
                }
            });
            control.append(area, warning);
            break;
        }
        case "string":
        default: {
            const input = el("input");
            input.type = "text";
            input.value = stringifyValue(rawValue);
            input.placeholder = ing.hint || "";
            input.addEventListener("input", () => onChange(input.value));
            control.append(input);
            break;
        }
    }
    return row;
}
