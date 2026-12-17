import { copyFile, mkdir, readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'

const root = new URL('../', import.meta.url)
const { version } = JSON.parse(await readFile(new URL('package.json', root), 'utf8'))
if (!/^\d+\.\d+\.\d+$/.test(version)) throw new Error('Expected an Android version in X.Y.Z format')

const artifacts = new URL('artifacts/', root)
const target = new URL(`planly-${version}-debug.apk`, artifacts)
await mkdir(artifacts, { recursive: true })
await copyFile(new URL('android/app/build/outputs/apk/debug/app-debug.apk', root), target)
console.log(fileURLToPath(target))
