/*
    buttonAssignments.js
    A shortcut script to display a dialog for managing shortcut button assignments
 */
// turn exceptions on...
exceptions = true;

// determine the current shortcut and button assignment that brought up this dialog (if it was assigned)...
let showKeep = false;
var keepButton, keepShortcut;
const currentShortcut = callStack.at(-1);
if (currentShortcut) {
    let currentButtons = buttonAssign();
    for (const [btn, sc] of Object.entries(currentButtons)) {
        if (sc === currentShortcut) {
            showKeep = true;
            keepButton = btn;
            keepShortcut = sc;
            break;
        }
    }
}

// names & assignments...
var availableButtons;
var availableShortcuts;
var currentAssignments;
const nameButtonSelect = "add-button-select";
const nameShortcutSelect = "add-shortcut-select";
const nameCurrent = "current";
const nameConfigs = "configs";
function validAssignment(res) {
    const btn = res[nameButtonSelect];
    const sc = res[nameShortcutSelect];
    if (btn && sc) {
        return availableButtons.includes(btn) && availableShortcuts.includes(sc);
    }
    return false;
}

function buildItems() {
    availableButtons = ["+", "-",
        "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
        "0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
        "Γ", "Δ", "Θ", "Λ", "Ξ", "Π", "Σ", "Φ", "Ψ", "Ω"];
    availableShortcuts = shortcuts();
    currentAssignments = [];
    let currentButtons = buttonAssign();
    for (const [btn, sc] of Object.entries(currentButtons)) {
        let idx = availableButtons.indexOf(btn);
        if (idx > -1) {
            availableButtons.splice(idx, 1);
        }
        idx = availableShortcuts.indexOf(sc);
        if (idx > -1) {
            availableShortcuts.splice(idx, 1);
        }
        currentAssignments.push({
            type: "group",
            gap: 0,
            name: btn,
            horizontal: true,
            items: [
                {
                    type: "button",
                    label: "Remove",
                    onClick: function (res, dlg) {
                        buttonAssign(btn, null);
                        buildItems();
                        const buttonsSelect = dlg.Control(nameButtonSelect);
                        buttonsSelect.Items(...availableButtons);
                        buttonsSelect.Value(btn);
                        const shortcutsSelect = dlg.Control(nameShortcutSelect);
                        shortcutsSelect.Items(...availableShortcuts);
                        shortcutsSelect.Value(sc);
                        buttonsSelect.SetFocused();
                        dlg.Control(nameCurrent).Items(...currentAssignments);
                    },
                    when: function (res, dlg) {
                        if (dlg.Get("keep-current")) {
                            return !(btn === keepButton && sc === keepShortcut);
                        }
                        return true;
                    }
                },
                {
                    type: "label",
                    label: "  Keep   ",
                    border: true,
                    padding: {lr:4, bottom: 2},
                    color: "#808080",
                    when: function (res, dlg) {
                        if (dlg.Get("keep-current")) {
                            return btn === keepButton && sc === keepShortcut;
                        }
                        return false;
                    }
                },

                /*
                                {
                                    type: "button",
                                    flat: true,
                                    label: "  Keep   ",
                                    when: function (res, dlg) {
                                        if (dlg.Get("keep-current")) {
                                            return btn === keepButton && sc === keepShortcut;
                                        }
                                        return false;
                                    }
                                },

                 */
                {
                    type: "label",
                    label: " Button "
                },
                {
                    type: "label",
                    label: btn,
                    bold: true,
                    border: true,
                    padding: [0,4,0,4]
                },
                {
                    type: "label",
                    label: " assigned to \""
                },
                {
                    type: "label",
                    label: sc,
                    bold: true
                },
                {
                    type: "label",
                    label: "\""
                }
            ]
        });
    }
    currentAssignments.sort((a, b) => a.name.localeCompare(b.name));
}

function saveConfig(name, dlg) {
    let obj = getCurrentConfig();
    obj[name] = buttonAssign();
    variable("button_configs", JSON.stringify(obj));
    dlg.Control(nameConfigs).Items(currentConfigNames());
}
function restoreConfig(name, dlg) {
    const obj = getCurrentConfig();
    if (obj.hasOwnProperty(name)) {
        const curr = obj[name];
        if (typeof curr === "object") {
            // clear existing...
            const currentButtons = buttonAssign();
            for (const [btn, sc] of Object.entries(currentButtons)) {
                buttonAssign(btn, null);
            }
            // set restored assignments...
            for (const [btn, sc] of Object.entries(curr)) {
                buttonAssign(btn, sc);
            }
            if (dlg.Get("keep-current")) {
                buttonAssign(keepButton, keepShortcut);
            }
            // update dialog...
            buildItems();
            const buttonsSelect = dlg.Control(nameButtonSelect);
            buttonsSelect.Items(...availableButtons);
            buttonsSelect.Value(0);
            const shortcutsSelect = dlg.Control(nameShortcutSelect);
            shortcutsSelect.Items(...availableShortcuts);
            shortcutsSelect.Value("");
            dlg.Control(nameCurrent).Items(currentAssignments);

        }
    }
}
function currentConfigNames() {
    let result = [];
    const obj = getCurrentConfig();
    for (const key of Object.keys(obj)) {
        result.push(key);
    }
    result.sort();
    return result;
}
function getCurrentConfig() {
    let result = {};
    const str = variable("button_configs");
    if (str) {
        try {
            const o = JSON.parse(str);
            if (typeof o === "object") {
                result = o;
            }
        } catch (_) {
        }
    }
    return result;
}

buildItems();
const dialog = [
    {
        type: "init",
        hide: ["ok", "cancel"],
        focused: nameButtonSelect
    },
    {
        type: "masterDetail",
        gap: 8,
        master: {
            type: "group",
            horizontal: true,
            items: [
                {
                    type: "button",
                    label: "Assign",
                    when: function (res) {
                        return validAssignment(res);
                    },
                    onClick: function (res, dlg) {
                        if (validAssignment(res)) {
                            const btn = res[nameButtonSelect];
                            const sc = res[nameShortcutSelect];
                            buttonAssign(btn, sc);
                            buildItems();
                            const buttonsSelect = dlg.Control(nameButtonSelect);
                            buttonsSelect.Items(...availableButtons);
                            buttonsSelect.Value(0);
                            const shortcutsSelect = dlg.Control(nameShortcutSelect);
                            shortcutsSelect.Items(...availableShortcuts);
                            shortcutsSelect.Value("");
                            dlg.Control(nameCurrent).Items(...currentAssignments);
                        }
                    }
                },
                {
                    type: "label",
                    label: " Assign ",
                    when: function (res) {
                        return !validAssignment(res);
                    }
                },
                {
                    type: "group",
                    horizontal: true,
                    gap: 0,
                    items: [
                        {
                            type: "label",
                            label: "button "
                        },
                        {
                            type: "dropdown",
                            name: nameButtonSelect,
                            maxWidth: 1,
                            initial: availableButtons[0],
                            options: availableButtons
                        }
                    ]
                },
                {
                    type: "group",
                    horizontal: true,
                    gap: 0,
                    items: [
                        {
                            type: "label",
                            label: "to shortcut "
                        },
                        {
                            type: "dropdown",
                            name: nameShortcutSelect,
                            options: availableShortcuts
                        }
                    ]
                }
            ]
        },
        detail: {
            type: "group",
            items: [
                {
                    type: "scroll",
                    name: nameCurrent,
                    when: function () {
                        return currentAssignments.length > 0;
                    },
                    border: true,
                    gap: 8,
                    padding: [4,8,4,0],
                    minWidth: 27,
                    height: -10,
                    items: currentAssignments
                },
                {
                    type: "group",
                    when: function () {
                        return currentAssignments.length == 0;
                    },
                    border: true,
                    minWidth: 27.5,
                    height: 13.75,
                    padding: [64,0,0,0],
                    items: {
                        type: "label",
                        label: "(no button assignments)",
                        italic: true,
                        alignment: "center"
                    },
                }
            ],
        }
    },
    {
        type: "group",
        horizontal: true,
        label: "Configs:",
        items: [
            {
                type: "dropdown",
                name: nameConfigs,
                options: currentConfigNames()
            },
            {
                type: "button",
                label: "Save",
                when: function (res, dlg) {
                    return dlg.Get(nameConfigs) !== "" && currentAssignments.length > 0;
                },
                onClick: function (res, dlg) {
                    const name = dlg.Get(nameConfigs);
                    if (name !== "" && currentAssignments.length > 0) {
                        saveConfig(name, dlg);
                    }
                }
            },
            {
                type: "button",
                label: "Restore",
                when: function (res, dlg) {
                    const name = dlg.Get(nameConfigs);
                    if (name !== "") {
                        return getCurrentConfig().hasOwnProperty(name);
                    }
                    return false;
                },
                onClick: function (res, dlg) {
                    const name = dlg.Get(nameConfigs);
                    if (name !== "") {
                        restoreConfig(name, dlg);
                    }
                }
            }
        ]
    },
    {
        type: "separator",
        width: 27,
    },
    {
        type: "group",
        horizontal: true,
        items: [
            {
                type: "button",
                label: "Done",
                onClick: function (res, dlg) {
                    dlg.Ok();
                }
            },
            {
                type: "button",
                label: "Clear",
                onClick: function (res, dlg) {
                    const currentButtons = buttonAssign();
                    for (const [btn, sc] of Object.entries(currentButtons)) {
                        buttonAssign(btn, null);
                    }
                    if (res["keep-current"]) {
                        buttonAssign(keepButton, keepShortcut);
                    }
                    buildItems();
                    const buttonsSelect = dlg.Control(nameButtonSelect);
                    buttonsSelect.Items(...availableButtons);
                    buttonsSelect.Value(0);
                    const shortcutsSelect = dlg.Control(nameShortcutSelect);
                    shortcutsSelect.Items(...availableShortcuts);
                    shortcutsSelect.Value("");
                    dlg.Control(nameCurrent).Items(currentAssignments);
                }
            },
            {
                type: "check",
                name: "keep-current",
                options: ["Keep current button"],
                initial: showKeep,
                when: function (res, dlg) {
                    return showKeep;
                }
            }
        ]
    }
];
promptDialog("Button Assignments", dialog);
