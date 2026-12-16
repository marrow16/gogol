// turn exceptions on...
exceptions = true;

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
if (!heatMapType) {
    heatMapType = "Activity";
    heatMap("All");
}
let width = gridWidth();
let height = gridHeight();
let zoom = 0.5;
let imageLiveHeatMap = new Image(width, height);

function updateHeatMap(dlg) {
    const wd = gridWidth(), ht = gridHeight();
    if (width != wd || height != ht) {
        width = wd;
        height = ht;
        const ctrl = dlg.Control("liveHeatmapImage");
        imageLiveHeatMap = new Image(width, height);
        ctrl.SetImage(imageLiveHeatMap);
        ctrl.Width(width * zoom);
    }
    imageLiveHeatMap.DrawImage(0, 0, heatMapImage({cellSize: 1}, heatMapType));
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
        }
    },
    {
        type: "select",
        name: "heatmapType",
        options: heatMapTypes,
        wrap: true,
        when: (res, dlg) => {
            return heatMap() === "All";
        }
    },
];
const dlg = new Dialog("Live Heat Map", dlgDef);
dlg.OnTimer(100, (res, dlg) => {
    updateHeatMap(dlg);
    dlg.Invalidate();
});
let extraHt = 0;
if (heatMap() === "All") {
    extraHt = 32;
}
dlg.ShowWindow({autoSize: true});
