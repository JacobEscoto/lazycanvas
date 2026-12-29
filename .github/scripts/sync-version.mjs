import { readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const version = process.argv[2]?.replace(/^v/, "");
if (!version) {
  throw new Error("usage: node sync-version.mjs <version>");
}

const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");

function replace(path, pattern, replacement) {
  const filePath = resolve(root, path);
  const content = readFileSync(filePath, "utf8");
  if (!pattern.test(content)) {
    throw new Error(`metadata pattern not found in ${path}`);
  }
  writeFileSync(filePath, content.replace(pattern, replacement));
}

replace("build/config.yml", /^  version: "[^"]*"/m, `  version: "${version}"`);
replace("build/linux/nfpm/nfpm.yaml", /^version: "[^"]*"/m, `version: "${version}"`);
replace(
  "build/windows/nsis/wails_tools.nsh",
  /(!define INFO_PRODUCTVERSION ")[^"]*(")/,
  `$1${version}$2`,
);

for (const plist of ["build/darwin/Info.plist", "build/darwin/Info.dev.plist"]) {
  replace(
    plist,
    /(<key>CFBundleVersion<\/key>\s*<string>)[^<]*(<\/string>)/,
    `$1${version}$2`,
  );
  replace(
    plist,
    /(<key>CFBundleShortVersionString<\/key>\s*<string>)[^<]*(<\/string>)/,
    `$1${version}$2`,
  );
}

const windowsInfoPath = resolve(root, "build/windows/info.json");
const windowsInfo = JSON.parse(readFileSync(windowsInfoPath, "utf8"));
windowsInfo.fixed.file_version = version;
for (const locale of Object.values(windowsInfo.info)) {
  locale.ProductVersion = version;
}
writeFileSync(windowsInfoPath, `${JSON.stringify(windowsInfo, null, 2)}\n`);

console.log(`Packaging metadata synced to ${version}`);
