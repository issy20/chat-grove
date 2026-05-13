#!/usr/bin/env node
// install.js — npm postinstall ダウンローダ
//
// process.platform / process.arch から GitHub Releases のバイナリ URL を組み立て、
// ダウンロードして bin/veer に配置する。
//
// 失敗時は警告を出して exit code 0 で終了 (npm install を成功させる)。
'use strict';

const fs = require('fs');
const path = require('path');
const https = require('https');

const PACKAGE = require('./package.json');
const REPO_OWNER = 'issy20';
const REPO_NAME = 'veer';
const VERSION = PACKAGE.version;

const PLATFORM_MAP = {
  darwin: 'darwin',
  linux: 'linux',
  win32: 'windows',
};

const ARCH_MAP = {
  x64: 'amd64',
  arm64: 'arm64',
};

function resolveAsset() {
  const os = PLATFORM_MAP[process.platform];
  const arch = ARCH_MAP[process.arch];
  if (!os || !arch) {
    return null;
  }
  // veer は darwin (arm64/amd64) + linux (amd64) + windows (amd64) のみサポート
  if (os === 'linux' && arch !== 'amd64') return null;
  if (os === 'windows' && arch !== 'amd64') return null;
  const ext = os === 'windows' ? '.exe' : '';
  const name = `veer-${VERSION}-${os}-${arch}${ext}`;
  const url = `https://github.com/${REPO_OWNER}/${REPO_NAME}/releases/download/v${VERSION}/${name}`;
  return { name, url, ext };
}

function downloadTo(url, dest, redirectsLeft = 5) {
  return new Promise((resolve, reject) => {
    https
      .get(url, (res) => {
        if (res.statusCode === 301 || res.statusCode === 302) {
          if (redirectsLeft <= 0) {
            reject(new Error('too many redirects'));
            return;
          }
          downloadTo(res.headers.location, dest, redirectsLeft - 1).then(resolve, reject);
          return;
        }
        if (res.statusCode !== 200) {
          reject(new Error(`HTTP ${res.statusCode}`));
          return;
        }
        const file = fs.createWriteStream(dest, { mode: 0o755 });
        res.pipe(file);
        file.on('finish', () => file.close(resolve));
        file.on('error', reject);
      })
      .on('error', reject);
  });
}

async function main() {
  const asset = resolveAsset();
  if (!asset) {
    console.warn(
      `[veer] unsupported platform: ${process.platform}/${process.arch}. ` +
        'Skipping download. Please install from https://github.com/issy20/veer/releases manually.',
    );
    return;
  }

  const binDir = path.join(__dirname, 'bin');
  fs.mkdirSync(binDir, { recursive: true });
  const dest = path.join(binDir, 'veer' + asset.ext);

  try {
    await downloadTo(asset.url, dest);
    console.log(`[veer] installed ${asset.name} -> ${dest}`);
  } catch (err) {
    console.warn(
      `[veer] failed to download ${asset.url}: ${err.message}. ` +
        'Please install manually from https://github.com/issy20/veer/releases.',
    );
  }
}

main().catch((err) => {
  console.warn('[veer] unexpected error during postinstall:', err);
});
