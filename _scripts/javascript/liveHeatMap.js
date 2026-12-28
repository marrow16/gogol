const heatMapTypes = [
    "Activity",
    "Age",
    "Longevity",
    "Occupancy",
    "Births",
    "Freshness",
    "Phase Parity"
];

let heatMapType = heatMap();
let width = gridWidth();
let height = gridHeight();
let zoom = 0.5;
let onStep = -1;
let imageLiveHeatMap = new Image(width, height);
const title = "Live Heat Map"
let topMost = false;

function updateHeatMap(dlg) {
    const wd = gridWidth(), ht = gridHeight();
    if (width !== wd || height !== ht) {
        width = wd;
        height = ht;
        const ctrl = dlg.Control("liveHeatmapImage");
        imageLiveHeatMap = new Image(width, height);
        ctrl.SetImage(imageLiveHeatMap);
        ctrl.Width(width * zoom);
    }
    const upd = heatMapImage({cellSize: 1, borders: false}, heatMapType);
    if (upd) {
        imageLiveHeatMap.DrawImage(0, 0, upd);
    }
}

const dlgDef = [
    {
        type: "init",
        onChange: (res, dlg) => {
            switch (res["name"]) {
                case "heatmapType":
                    heatMapType = heatMapTypes[res["value"]];
                    updateHeatMap(dlg);
                    break;
            }
        }
    },
    {
        type: "group",
        horizontal: true,
        gap: 4,
        items: [
            {
                type: "iconButton",
                image: "close",
                onClick: (res, dlg) => {
                    dlg.Close();
                }
            },
            {
                type: "label",
                label: title,
                when: (res, dlg) => {
                    return !dlg.WindowFocused();
                }
            },
            {
                type: "label",
                label: title,
                bold: true,
                when: (res, dlg) => {
                    return dlg.WindowFocused();
                }
            },
            {
                type: "iconButton",
                image: "pin",
                when: (res, dlg) => {
                    return !topMost;
                },
                onClick: (res, dlg) => {
                    topMost = true;
                    dlg.Top();
                }
            }
        ]
    },
    {
        type: "image",
        name: "liveHeatmapImage",
        image: imageLiveHeatMap,
        width: width * zoom,
        proportionate: true,
        onClick: (res, dlg) => {
            zoom = zoom * 1.25;
            if (zoom > 2) {
                zoom = 0.5;
            }
            const ctrl = dlg.Control("liveHeatmapImage");
            ctrl.Width(width * zoom);
        },
        when: (res, dlg) => {
            const step = stepCount();
            if (onStep !== step) {
                onStep = step;
                updateHeatMap(dlg);
            }
            return true;
        }
    },
    {
        type: "group",
        horizontal: true,
        items: [
            {
                type: "select",
                name: "heatmapType",
                options: heatMapTypes,
                wrap: true,
                when: (res, dlg) => {
                    return heatMap() === "All";
                }
            },
            {
                type: "button",
                label: "Reset",
                onClick: (res, dlg) => {
                    const wasRunning = running();
                    heatMap(heatMap());
                    updateHeatMap(dlg);
                    if (wasRunning) {
                        run();
                    }
                }
            }
        ]
    }
];
const dialog = new Dialog(title, dlgDef);

function ShowWindow() {
    if (!heatMapType) {
        heatMapType = "Activity";
        heatMap("All");
    }
    dialog.ShowWindow({top: topMost, autoSize: true, padding: 4, titleBar: false});
}

// is this called by require()?
if (typeof module === "undefined") {
    // not required
    exceptions = true;
    ShowWindow();
} else {
    // required - set exports...
    module.exports = {
        ShowWindow,
    };
}
