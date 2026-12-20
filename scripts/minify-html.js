const fs = require("fs");
const path = require("path");
const { minify } = require("@swc/html");

const SRC_DIR = path.join(__dirname, "../web");
const DEST_DIR = path.join(__dirname, "../web-dist");

const FILES = fs
    .readdirSync(SRC_DIR)
    .filter(function (file) {
        return file.endsWith(".html");
    })
    .sort();

async function processFile(file) {
    const srcPath = path.join(SRC_DIR, file);
    const destPath = path.join(DEST_DIR, file);
    const content = fs.readFileSync(srcPath, "utf-8");
    const { code } = await minify(content, {
        collapseWhitespaces: "all",
        removeComments: true,
        minifyJs: true,
        minifyCss: true,
        removeEmptyAttributes: true,
        removeRedundantAttributes: "all",
        tagOmission: false
    });
    const destDir = path.dirname(destPath);
    fs.mkdirSync(destDir, { recursive: true });
    fs.writeFileSync(destPath, code, "utf-8");
}

function copyStatic() {
    const assetsSrc = path.join(SRC_DIR, "assets");
    const assetsDest = path.join(DEST_DIR, "assets");
    const svgDest = path.join(assetsDest, "svg");

    fs.rmSync(svgDest, { recursive: true, force: true });
    fs.mkdirSync(assetsDest, { recursive: true });
    fs.cpSync(path.join(assetsSrc, "svg"), svgDest, { recursive: true });

    for (const file of fs.readdirSync(assetsSrc)) {
        if (file.endsWith(".json") || file.endsWith(".png")) {
            fs.copyFileSync(
                path.join(assetsSrc, file),
                path.join(assetsDest, file)
            );
        }
    }
}

async function main() {
    await Promise.all(FILES.map(processFile));
    copyStatic();
}

main();
