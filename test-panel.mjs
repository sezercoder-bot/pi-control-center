// Run the compiled dashboard against a simulated device without a browser.
import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import vm from "node:vm"

const elements = new Map()
const get = id => {
    if (!elements.has(id)) elements.set(id, {append() {}, click() {}})
    return elements.get(id)
}
const sample = {cpu: 0, ram: 20, disk: 10, uptime: 60, temp: null, machine: "test"}
let file
const context = vm.createContext({
    document: {
        getElementById: get,
        createElement: get,
        querySelector: () => ({height:160, width:900, getContext: () => ({clearRect() {}, fillRect() {}})})
    },
    Blob, AbortSignal,
    URL: {createObjectURL(blob) {file = blob; return "blob:test"}},
    setInterval() {}, setTimeout() {},
    fetch: async () => ({ok: true, json: async () => ({...sample})})
})
vm.runInContext(readFileSync("app.js", "utf8"), context)
await new Promise(resolve => setImmediate(resolve))
const refresh = () => vm.runInContext("refresh()", context)
for (let i = 1; i <= 60; i++) {
    sample.cpu = i
    await refresh()
}
assert.match(get("trend").textContent, /60 ölçüm · Ortalama %30.5 · En yüksek %60.0/)
get("pause").onclick()
sample.cpu = 88
await refresh()
get("csv").onclick()
const lines = (await file.text()).trimEnd().split("\r\n")
assert.equal(lines.length, 61)
assert.match(lines[1], /,1,20,10,$/)
assert.match(lines[60], /,60,20,10,$/)
get("save").onclick()
assert.equal(JSON.parse(await file.text()).cpu, 60)
console.log("Rolling history, pause, CSV and JSON passed")
const select = get("metric")
select.value = "ram"
select.onchange()
assert.match(get("trend").textContent, /Bellek.*P95 %20.0/)
select.value = "temp"
select.onchange()
assert.match(get("trend").textContent, /Ölçüm yok/)
sample.temp = 63
get("pause").onclick()
await new Promise(resolve => setImmediate(resolve))
assert.match(get("trend").textContent, /P95 63.0 °C · Eksik 59/)
select.value = "disk"
select.onchange()
assert.match(get("trend").textContent, /Disk.*P95 %10.0/)
