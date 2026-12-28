exceptions = true;

let names = [];
let urls = {};

function doScan(res, dlg) {
    dlg.Set("error", null);
    const path = res["path"]+"/";
    const url = "https://api.github.com/repos/"+res["owner"]+"/"+res["repo"]+"/git/trees/"+res["branch"]+"?recursive=1";
    names = [];
    urls = {};
    dlg.Control("items").Items(names);
    try {
        const req = new Request(url);
        const response = req.Send();
        if (response.StatusCode() === 200) {
            const contents = JSON.parse(response.Body());
            names = [];
            urls = {};
            for (const item of contents["tree"]) {
                if (item["type"] === "blob" && item["path"].endsWith(".rle") && item["path"].startsWith(path)) {
                    names.push(item["path"]);
                    urls[item["path"]] = item["url"];
                }
            }
            dlg.Control("items").Items(names);
        } else {
            dlg.Set("error", ""+response.StatusCode());
        }
    } catch (e) {
        dlg.Set("error", ""+e);
    }
}

function copyRle(dlg, url) {
    try {
        const response = http.Get(url);
        if (response.StatusCode() === 200) {
            const item = JSON.parse(response.Body());
            if (item && item["encoding"] === "base64") {
                const decoded = atob(item["content"]);
                dlg.SetClipboard(decoded);
            }
        }
    } catch (e) {
        console.error("copy rle", e);
    }
}

function addCaptured(url) {
    try {
        const response = http.Get(url);
        if (response.StatusCode() === 200) {
            const item = JSON.parse(response.Body());
            if (item && item["encoding"] === "base64") {
                const decoded = atob(item["content"]);
                const patt = new Pattern(decoded);
                addCapturedPattern(patt);
            }
        }
    } catch (e) {
        console.error("copy rle", e);
    }
}

const dialog = [
    {
        type: "init",
        hide: ["ok", "cancel"]
    },
    {
        type: "string",
        name: "owner",
        label: "Owner:",
        maxLen: 10,
        initial: "marrow16"
    },
    {
        type: "string",
        name: "repo",
        label: "Repo:",
        maxLen: 10,
        initial: "gogol"
    },
    {
        type: "string",
        name: "branch",
        label: "Branch:",
        maxWidth: 10,
        initial: "main"
    },
    {
        type: "string",
        name: "path",
        label: "Path:",
        maxWidth: 16,
        initial: "gui/builtin_patterns"
    },
    {
        type: "group",
        label: " ",
        horizontal: true,
        items: [
            {
                type: "button",
                label: "Scan",
                onClick: doScan
            },
            {
                type: "label",
                name: "err",
                label: "error?",
                color: "#ff0000",
                italic: true,
                when: (res, dlg) => {
                    const error = res["error"];
                    if (error) {
                        dlg.Set("err", error);
                        return true;
                    }
                    return false;
                }
            }
        ]
    },
    {
        type: "group",
        when: (res, dlg) => {
            return names.length > 0;
        },
        items: [
            {
                type: "list",
                name: "items",
                maxLen: 10,
                options: [],
                maxWidth: 30,
                minWidth: 30
            },
            {
                type: "group",
                horizontal: true,
                items: [
                    {
                        type: "button",
                        label: "Add Captured",
                        onClick: (res, dlg) => {
                            const selected = res["items"];
                            if (selected >= 0 && selected < names.length) {
                                const url = urls[names[selected]];
                                if (url) {
                                    addCaptured(url);
                                }
                            }
                        }
                    },
                    {
                        type: "button",
                        label: "Copy RLE",
                        onClick: (res, dlg) => {
                            const selected = res["items"];
                            if (selected >= 0 && selected < names.length) {
                                const url = urls[names[selected]];
                                if (url) {
                                    copyRle(dlg, url);
                                }
                            }
                        }
                    }
                ]
            },
        ]
    }
];
promptDialog("Git Repo patterns explore", dialog);