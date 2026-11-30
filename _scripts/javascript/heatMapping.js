/*
    heatMapping.js
    A shortcut script to display a menu for revealing heat map types
    Plus a dialog to adjust the heat map colors
 */
const heatMapTypes = ["Activity", "Age", "Births", "Freshness", "Longevity", "Occupancy", "Phase Parity"];
const options = ["Activity", "Age", "Births", "Freshness", "Longevity", "Occupancy", "Phase Parity", "--", "Reset", "Colors..."];
const defaultColors = [
    "#0f18b4", // deep blue
    "#1e5aff", // blue
    "#3cc8ff", // cyan
    "#f5f5eb", // near white
    "#ffdc50", // yellow
    "#ff8c14", // orange
    "#dc280a", // red
    "#6e0000", // dark red
];
stop();
// only show menu if "All" heat map is enabled...
if (heatMap() === "All") {
    let initial = parseInt(variable("show_hmt"), 10); // see if we had a saved selection
    if (Number.isNaN(initial)) {
        initial = 0;
    }
    const menu = new Menu("Show Heat Map", initial, (n) => {
        if (n < heatMapTypes.length) {
            // the callback is activated when option has changed
            // show the currently selected and store the value
            heatMapReveal(heatMapTypes[n]);
            variable("show_hmt", n);
        }
    }, ...options);
    // show the initially selected heat map type...
    heatMapReveal(heatMapTypes[initial]);
    let reShow = false;
    var idx;
    do {
        reShow = false;
        // show the menu...
        const idx = menu.Activate();
        // returned from menu...
        if (idx >= 0 && idx < heatMapTypes.length) {
            // set the showing heat map to that selected...
            if (idx !== parseInt(variable("show_hmt"), 10)) {
                heatMapReveal(heatMapTypes[idx]);
                variable("show_hmt", idx);
            }
        } else if (idx === heatMapTypes.length) {
            reShow = true;
            // reset...
            heatMap("All");
            // and show the heat map display again...
            let hmt = parseInt(variable("show_hmt"), 10); // see if we had a saved selection
            if (Number.isNaN(hmt)) {
                hmt = 0;
            }
            heatMapReveal(heatMapTypes[hmt]);
        } else if (idx === heatMapTypes.length+1) {
            reShow = true;
            showColorsDialog();
        } else {
            // nothing selected (Esc pressed)...
            heatMapReveal(null); // null arg turns heat map display off
        }
    } while (reShow);
} else {
    // shows whatever heat map is available
    // if heat mapping is not enabled - the following does nothing
    heatMapReveal();
}

function showColorsDialog() {
    let currentColors = heatMapColors();
    if (currentColors.length === 0) {
        currentColors = defaultColors.slice();
    }
    let colorsDialog = buildColorsDialog(currentColors);
    colorsDialog.OnChange(function (res, dlg) {
        let index = parseInt(res["name"], 10);
        if (!Number.isNaN(index) && index >= 0 && index < currentColors.length) {
            currentColors[index] = res["value"];
        }
    });
    result = colorsDialog.Activate();
    if (result) {
        heatMapColors(...currentColors);
        let hmt = parseInt(variable("show_hmt"), 10);
        if (Number.isNaN(hmt)) {
            hmt = 0;
        }
        heatMapReveal(heatMapTypes[hmt]);
    }
}

function buildColorsDialog(currentColors) {
    let ctrls = buildColorControls(currentColors);
    return new Dialog("Heat Map Colors", [
        {
            type: "init",
            hide: ["ok", "cancel"],
            focused: "0"
        },
        {
            type: "group",
            name: "colors",
            gap: 4,
            padding: 0,
            items: ctrls
        },
        {
            type: "separator",
            width: 12
        },
        {
            type: "group",
            horizontal: true,
            items: [
                {
                    type: "button",
                    label: "Ok",
                    onClick: function (res, dlg) {
                        dlg.Ok();
                    }
                },
                {
                    type: "button",
                    label: "Cancel",
                    onClick: function (res, dlg) {
                        dlg.Cancel();
                    }
                },
                {
                    type: "button",
                    label: "Reset",
                    onClick: function (res, dlg) {
                        currentColors.splice(0, currentColors.length, ...defaultColors);
                        let group = dlg.Control("colors");
                        group.Items(buildColorControls(currentColors));
                    }
                }
            ]
        }
    ]);
}
function buildColorControls(colors) {
    let result = [];
    colors.forEach((item, index) => {
        result.push({
            type: "group",
            horizontal: true,
            items: [
                {
                    type: "button",
                    label: "+",
                    flat: true,
                    onClick: function (res, dlg) {
                        let group = dlg.Control("colors");
                        colors.splice(index, 0, colors[index]);
                        group.Items(buildColorControls(colors));
                        dlg.SetFocused(""+index);
                    }
                },
                {
                    type: "button",
                    label: "-",
                    flat: true,
                    onClick: function (res, dlg) {
                        if (colors.length > 2) {
                            let group = dlg.Control("colors");
                            colors.splice(index, 1);
                            group.Items(buildColorControls(colors));
                            if (index < colors.length) {
                                dlg.SetFocused("" + index);
                            } else {
                                dlg.SetFocused(""+(colors.length));
                            }
                        }
                    }
                },
                {
                    type: "color",
                    name: ""+index,
                    initial: item
                },
                {
                    type: "button",
                    label: "+",
                    flat: true,
                    when: function () {
                        return index === colors.length -1;
                    },
                    onClick: function (res, dlg) {
                        let group = dlg.Control("colors");
                        colors.push(colors[index]);
                        group.Items(buildColorControls(colors));
                        dlg.SetFocused(""+(index+1));
                    }
                }
            ]
        });
    });
    return result;
}
