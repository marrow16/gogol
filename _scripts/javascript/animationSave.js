/*
    animationSave.js
    A shortcut script to display a dialog for saving grid animations (from the record instrument)
 */
// turn exceptions on...
exceptions = true;
// this function is used by the dialog onChange...
function onChange(res, dlg) {
    const available = dlg.Get("available");
    var start, frames;
    switch (res["name"]) {
        case "file":
            dlg.Hide("err"); // clear any displayed error when file input is changed
            dlg.Hide("overwrite");
            // update the format radio buttons according to file extension...
            const path = res["value"];
            const ext = path.slice(path.lastIndexOf('.'));
            const curr = dlg.Get("format");
            if (ext === ".gif" && curr !== "Gif") {
                dlg.Set("format", "Gif");
            }
            if (ext === ".mp4" && curr != "Mp4") {
                dlg.Set("format", "Mp4");
            }
            break;
        case "start":
            // make sure start+max frames does not exceed available frames...
            start = res["value"];
            frames = dlg.Get("frames");
            if (frames > 0 && (start + frames) > available) {
                frames = available - start;
                if (frames >= 0) {
                    dlg.Set("frames", available - start);
                } else {
                    dlg.Set("frames", 0);
                }
            }
            break;
        case "frames":
            // make sure start+max frames does not exceed available frames...
            start = dlg.Get("start");
            frames = res["value"];
            if ((start + frames) > available) {
                dlg.Set("frames", available - start);
            }
            break;
    }
}
// dynamic dialog controls...
let framesAvailable = {
    type: "label",
    label: "Frames available: 0",
    bold: true
};
let framesStart = {
    type: "int",
    name: "start",
    label: "Start frame:",
    min: 0,
    // max - set to frames available when dialog shown
    maxLen: 6,
    spinner: true,
    initial: 0
};
let framesMax = {
    type: "int",
    name: "frames",
    min: 0,
    // max - set to frames available when dialog shown
    maxLen: 6,
    spinner: true,
    initial: 0
};
// dialog definition...
const dialog = [
    {
        type: "init",
        func: function (res, dlg) {
            // initialize the frames available setting...
            dlg.Set("available", recordInstrument().FramesCount());
        },
        onChange: onChange, // callback for dialog control changes
        focused: "start",
        hide: ["err", "overwrite"]
    },
    {
        type: "ok",
        label: "Save",
        onClick: function (res, dlg) {
            let path = res["file"];
            if (!path) {
                // no filename entered - show error...
                dlg.Set("err", "Please select a filename");
                dlg.Show("err");
                dlg.SetFocused("file");
                return true; // returning true prevents dialog close
            } else {
                let info = files.info(path);
                if (info && info.isDir) {
                    // filename is a dir...
                    dlg.Set("err", "Please select a filename (not a directory!)");
                    dlg.Show("err");
                    dlg.SetFocused("file");
                    return true; // returning true prevents dialog close
                } else if (info) {
                    // file exists - overwrite?...
                    dlg.Hide("err");
                    dlg.Show("overwrite");
                    dlg.SetFocused("overwrite-yes");
                    return true; // returning true prevents dialog close
                }
            }
        }
    },
    framesAvailable,
    framesStart,
    {
        type: "group",
        label: "Max. Frames:",
        horizontal: true,
        items: [
            framesMax,
            {
                type: "label",
                label: "(zero for end)",
            }
        ]
    },
    {
        type: "file",
        name: "file",
        label: "File:",
        title: "Select Animation File",
        extensions: [".gif", ".mp4"],
        allowDirs: false,
        maxWidth: 30,
    },
    {
        // error display label...
        type: "label",
        name: "err",
        label: "err",
        color: "#ff0000",
        bold: true,
        italic: true,
        small: true,
        indent: true // aligns it with the control
    },
    {
        // overwrite confirm...
        type: "group",
        name: "overwrite",
        label: " ",
        horizontal: true,
        items: [
            {
                type: "label",
                label: "Overwrite?",
                bold: true,
            },
            {
                type: "button",
                name: "overwrite-yes",
                label: "Yes",
                onClick: function (res, dlg) {
                    dlg.Hide("overwrite");
                    dlg.Ok();
                }
            },
            {
                type: "button",
                label: "No",
                onClick: function (res, dlg) {
                    dlg.Hide("overwrite");
                    dlg.SetFocused("file");
                }
            }
        ]
    },
    {
        type: "radio",
        name: "format",
        label: "Format:",
        options: ["Gif", "Mp4"],
        horizontal: true,
        initial: 0,
    },
    {
        type: "group",
        label: "Overrides:",
        items: [
            {
                type: "group",
                padding: 0,
                gap: 0,
                items: [
                    {
                        type: "check",
                        name: "useOverrides",
                        options: [""] // just the checkbox without label after
                    },
                    {
                        type: "group",
                        when: function (res) {
                            // only show these controls when checkbox checked...
                            return res["useOverrides"];
                        },
                        gap: 4,
                        padding: 0,
                        items: [
                            {
                                type: "color",
                                name: "aliveColor",
                                label: "Alive:",
                                initial: cellAliveColor()
                            },
                            {
                                type: "color",
                                name: "deadColor",
                                label: "Dead:",
                                initial: cellDeadColor()
                            },
                            {
                                type: "group",
                                horizontal: true,
                                label: "Border:",
                                padding: 0,
                                items: [
                                    {
                                        type: "color",
                                        name: "borderColor",
                                        initial: cellBorderColor()
                                    },
                                    {
                                        type: "check",
                                        name: "borders",
                                        options: ["Show borders"],
                                        initial: borders()
                                    }
                                ]
                            },
                            {
                                type: "int",
                                name: "cellSize",
                                label: "Cell size:",
                                min: 1,
                                max: 16,
                                maxLen: 3,
                                spinner: true,
                                initial: cellSize()
                            }
                        ]
                    }
                ]
            }
        ]
    },
    {
        type: "group",
        label: "Metadata:",
        items: [
            {
                type: "group",
                padding: 0,
                gap: 0,
                items: [
                    {
                        type: "check",
                        name: "useMetadata",
                        options: [""] // just the checkbox without label after
                    },
                    {
                        when: function (res) {
                            // only show when useMetadata is checked...
                            return res["useMetadata"];
                        },
                        type: "text",
                        name: "metadata",
                        initial: "artist:me",
                        maxLines: 4,
                        maxWidth: 31,
                        mono: true
                    }
                ]
            }
        ]
    }
];

// get the record instrument
let ri = recordInstrument();
// check that record instrument is active...
if (ri) {
    if (ri.FramesCount() > 0) {
        let available = ri.FramesCount();
        // setup dialog controls according to record instrument...
        framesAvailable["label"] = "Frames available: "+available;
        framesStart["max"] = available-1;
        framesMax["max"] = available;
        // show the dialog and wait for response...
        const response = promptDialog("Save Animation", dialog);
        if (response) {
            // a response indicates the dialog wasn't cancelled
            status("Saving...");
            try {
                let filepath = response["file"];
                let ext = ".gif";
                let settings = {};
                if (response["format"] === "Mp4") {
                    settings["format"] = "mp4";
                    ext = ".mp4";
                } else {
                    settings["format"] = "gif";
                }
                if (!filepath.toLowerCase().endsWith(ext)) {
                    filepath += ext;
                }
                if (response["useOverrides"]) {
                    settings["aliveColor"] = response["aliveColor"];
                    settings["deadColor"] = response["deadColor"];
                    settings["borderColor"] = response["borderColor"];
                    settings["borders"] = response["borders"];
                    settings["cellSize"] = response["cellSize"];
                }
                let metadata = null;
                if (response["useMetadata"]) {
                    const str = response["metadata"];
                    metadata = Object.fromEntries(
                        str.trim().split("\n").flatMap(line => {
                            const i = line.indexOf(":");
                            return i < 0 ? [] : [[line.slice(0, i).trim(), line.slice(i + 1).trim()]];
                        })
                    );
                }
                // do the actual animation save...
                animationSave(filepath, response["start"], response["frames"], metadata, settings);
                status("Saved");
            } catch (e) {
                status("Save error (see log)");
            }
        }
    } else {
        status("No recorded steps");
    }
} else {
    status("Record not enabled");
}
