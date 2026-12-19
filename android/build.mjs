// 构建「非正常学习」Android WebView 客户端 APK（不依赖 Gradle，直接调用 Android SDK 构建工具）
// 用法：node android/build.mjs [--url=https://你的正式域名/] [--sdk=G:/DevTools/Android/Sdk]
// 说明：APP 直连正式服务器，服务器地址在构建时写入（默认占位 https://study.example.com/）。
//       aapt2 等工具对中文路径支持不佳，所有中间产物在系统临时目录（纯英文路径）中构建，最后拷回项目。
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import zlib from 'node:zlib'
import { execSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const rootDir = path.resolve(here, '..')
const args = Object.fromEntries(process.argv.slice(2).map((a) => a.replace(/^--/, '').split('=')).map(([k, v]) => [k, v ?? true]))

const SDK = args.sdk || process.env.ANDROID_HOME || 'G:/DevTools/Android/Sdk'
const BUILD_TOOLS = path.join(SDK, 'build-tools', '34.0.0')
const ANDROID_JAR = path.join(SDK, 'platforms', 'android-34', 'android.jar')
const BT = (name) => path.join(BUILD_TOOLS, name).replace(/\\/g, '/')

// 正式服务器地址：构建时通过 --url=https://your.domain/ 指定（默认占位域名，部署后重新构建即可）
let DEFAULT_URL = args.url ? String(args.url).trim() : 'https://study.example.com/'
if (!/^https?:\/\//.test(DEFAULT_URL)) {
  console.error('无效的服务器地址：请使用 --url=https://你的域名/ 形式（需带 http:// 或 https://）')
  process.exit(1)
}
if (!DEFAULT_URL.endsWith('/')) DEFAULT_URL += '/'

const build = path.join(os.tmpdir(), 'studyhub-android-build')
const distDir = path.join(build, 'dist')
const res = path.join(build, 'res')
fs.rmSync(build, { recursive: true, force: true })
fs.mkdirSync(path.join(build, 'src', 'com', 'qiuxi', 'studyhub'), { recursive: true })
fs.mkdirSync(path.join(build, 'assets'), { recursive: true })
fs.mkdirSync(path.join(build, 'gen'), { recursive: true })
fs.mkdirSync(path.join(build, 'classes'), { recursive: true })
fs.mkdirSync(path.join(build, 'dex'), { recursive: true })
fs.mkdirSync(distDir, { recursive: true })
fs.mkdirSync(res, { recursive: true })

// ---- 1. 复制资源与源码（替换默认服务器地址） ----
function copyDir(src, dst) {
  fs.mkdirSync(dst, { recursive: true })
  for (const ent of fs.readdirSync(src, { withFileTypes: true })) {
    const s = path.join(src, ent.name)
    const d = path.join(dst, ent.name)
    if (ent.isDirectory()) copyDir(s, d)
    else fs.copyFileSync(s, d)
  }
}
copyDir(path.join(here, 'res'), res)
fs.copyFileSync(path.join(here, 'AndroidManifest.xml'), path.join(build, 'AndroidManifest.xml'))
// src 下所有 Java 文件都参与编译；服务器地址在构建时写入每个文件
const javaDir = path.join(here, 'src', 'com', 'qiuxi', 'studyhub')
const javaFiles = fs.readdirSync(javaDir).filter((f) => f.endsWith('.java')).sort()
for (const f of javaFiles) {
  const code = fs.readFileSync(path.join(javaDir, f), 'utf8').replaceAll('__DEFAULT_URL__', DEFAULT_URL)
  fs.writeFileSync(path.join(build, 'src', 'com', 'qiuxi', 'studyhub', f), code, 'utf8')
}
const offlineHtml = fs.readFileSync(path.join(here, 'assets', 'offline.html'), 'utf8').replaceAll('__DEFAULT_URL__', DEFAULT_URL)
fs.writeFileSync(path.join(build, 'assets', 'offline.html'), offlineHtml, 'utf8')

// ---- 2. 生成启动图标 PNG（纯 Node 手写 PNG 编码） ----
const crcTable = (() => {
  const t = new Uint32Array(256)
  for (let n = 0; n < 256; n++) {
    let c = n
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
    t[n] = c >>> 0
  }
  return t
})()
function crc32(buf) {
  let c = 0xffffffff
  for (let i = 0; i < buf.length; i++) c = crcTable[(c ^ buf[i]) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}
function chunk(type, data) {
  const len = Buffer.alloc(4)
  len.writeUInt32BE(data.length)
  const t = Buffer.from(type, 'ascii')
  const crc = Buffer.alloc(4)
  crc.writeUInt32BE(crc32(Buffer.concat([t, data])))
  return Buffer.concat([len, t, data, crc])
}
function encodePng(w, h, rgba) {
  const stride = w * 4 + 1
  const raw = Buffer.alloc(stride * h)
  for (let y = 0; y < h; y++) {
    raw[y * stride] = 0
    rgba.copy(raw, y * stride + 1, y * w * 4, (y + 1) * w * 4)
  }
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(w, 0)
  ihdr.writeUInt32BE(h, 4)
  ihdr[8] = 8
  ihdr[9] = 6
  const sig = Buffer.from([137, 80, 78, 71, 13, 10, 26, 10])
  return Buffer.concat([sig, chunk('IHDR', ihdr), chunk('IDAT', zlib.deflateSync(raw, { level: 9 })), chunk('IEND', Buffer.alloc(0))])
}
function inRound(px, py, x0, y0, x1, y1, r) {
  const cx = Math.min(Math.max(px, x0 + r), x1 - r)
  const cy = Math.min(Math.max(py, y0 + r), y1 - r)
  const dx = px - cx
  const dy = py - cy
  return px >= x0 && px <= x1 && py >= y0 && py <= y1 && dx * dx + dy * dy <= r * r
}
function makeIcon(size) {
  const rgba = Buffer.alloc(size * size * 4)
  const S = size
  for (let y = 0; y < S; y++) {
    for (let x = 0; x < S; x++) {
      const px = x + 0.5
      const py = y + 0.5
      let r = 0, g = 0, b = 0, a = 0
      if (inRound(px, py, 0, 0, S, S, S * 0.22)) {
        r = 91; g = 140; b = 255; a = 255
        if (inRound(px, py, S * 0.22, S * 0.24, S * 0.78, S * 0.76, S * 0.08)) {
          r = 255; g = 255; b = 255
          const lineY1 = py > S * 0.4 && py < S * 0.46 && px > S * 0.32 && px < S * 0.68
          const lineY2 = py > S * 0.54 && py < S * 0.6 && px > S * 0.32 && px < S * 0.6
          if (lineY1 || lineY2) { r = 91; g = 140; b = 255 }
        }
        const dx = px - S * 0.74
        const dy = py - S * 0.26
        if (dx * dx + dy * dy < S * 0.1 * S * 0.1) { r = 255; g = 255; b = 255 }
      }
      const i = (y * S + x) * 4
      rgba[i] = r; rgba[i + 1] = g; rgba[i + 2] = b; rgba[i + 3] = a
    }
  }
  return encodePng(S, S, rgba)
}
const density = { mdpi: 48, hdpi: 72, xhdpi: 96, xxhdpi: 144, xxxhdpi: 192 }
for (const [name, size] of Object.entries(density)) {
  const dir = path.join(res, `mipmap-${name}`)
  fs.mkdirSync(dir, { recursive: true })
  fs.writeFileSync(path.join(dir, 'ic_launcher.png'), makeIcon(size))
}

// ---- 3. 调用 Android SDK 工具链（全部在临时目录内用相对路径） ----
function run(cmd) {
  console.log('> ' + cmd)
  execSync(cmd, { stdio: 'inherit', cwd: build })
}
const q = (p) => `"${p}"`

run(`${q(BT('aapt2.exe'))} compile --dir res -o res.zip`)
run(
  `${q(BT('aapt2.exe'))} link -o base.apk -I ${q(ANDROID_JAR)} --manifest AndroidManifest.xml -R res.zip --java gen -A assets --min-sdk-version 23 --target-sdk-version 34 --auto-add-overlay`
)
run(`javac --release 11 -encoding UTF-8 -cp ${q(ANDROID_JAR)} -d classes ${javaFiles.map((f) => q('src/com/qiuxi/studyhub/' + f)).join(' ')}`)
function collectClasses(dir) {
  const out = []
  for (const f of fs.readdirSync(dir)) {
    const p = path.join(dir, f)
    if (fs.statSync(p).isDirectory()) out.push(...collectClasses(p))
    else if (f.endsWith('.class')) out.push(path.relative(build, p).replace(/\\/g, '/'))
  }
  return out
}
const classFiles = collectClasses(path.join(build, 'classes'))
run(`${q(BT('d8.bat'))} --release --lib ${q(ANDROID_JAR)} --min-api 23 --output dex ${classFiles.map(q).join(' ')}`)

fs.copyFileSync(path.join(build, 'base.apk'), path.join(build, 'unsigned.apk'))
run(`jar --update --file unsigned.apk -C dex classes.dex`)
run(`${q(BT('zipalign.exe'))} -f 4 unsigned.apk aligned.apk`)

const ksHere = path.join(here, 'studyhub.keystore')
const ksBuild = path.join(build, 'studyhub.keystore')
if (fs.existsSync(ksHere)) {
  fs.copyFileSync(ksHere, ksBuild)
} else {
  run(
    `keytool -genkeypair -v -keystore studyhub.keystore -alias studyhub -keyalg RSA -keysize 2048 -validity 10000 -storepass studyhub123 -keypass studyhub123 -dname "CN=Qiuxi, OU=StudyHub, O=StudyHub, L=Local, ST=Local, C=CN"`
  )
  fs.copyFileSync(ksBuild, ksHere)
}
run(
  `${q(BT('apksigner.bat'))} sign --ks studyhub.keystore --ks-key-alias studyhub --ks-pass pass:studyhub123 --key-pass pass:studyhub123 --out dist/studyhub-app.apk aligned.apk`
)
run(`${q(BT('apksigner.bat'))} verify --verbose dist/studyhub-app.apk`)
run(`${q(BT('aapt2.exe'))} dump badging dist/studyhub-app.apk | head -6`.replace('| head -6', ''))

// ---- 4. 拷回项目 ----
const signedApk = path.join(distDir, 'studyhub-app.apk')
fs.mkdirSync(path.join(here, 'dist'), { recursive: true })
fs.copyFileSync(signedApk, path.join(here, 'dist', 'studyhub-app.apk'))
const publicDir = path.join(rootDir, 'web', 'public', 'downloads')
fs.mkdirSync(publicDir, { recursive: true })
fs.copyFileSync(signedApk, path.join(publicDir, 'studyhub-app.apk'))
try {
  fs.rmSync(path.join(publicDir, 'studyhub-app.txt'), { force: true })
} catch {
  /* ignore */
}

const stat = fs.statSync(signedApk)
console.log(`\nAPK OK: ${path.join(here, 'dist', 'studyhub-app.apk')}`)
console.log(`default server url: ${DEFAULT_URL}`)
console.log(`size: ${(stat.size / 1024).toFixed(1)} KB (${(stat.size / 1024 / 1024).toFixed(2)} MB)`)
