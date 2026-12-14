interface Sample {
    machine: string
    uptime: number
    cpu: number
    ram: number
    disk: number
    temp: number | null
}

const byId = (id: string) => document.getElementById(id)!
const fields = [
    ["cpu", "İşlemci"], ["ram", "Bellek"], ["disk", "Disk"], ["temp", "Sıcaklık"]
] as const
const canvas = document.querySelector("canvas")!
type Reading = Pick<Sample, "cpu" | "ram" | "disk" | "temp"> & { utc: string }
const readings: Reading[] = []
const csvButton = byId("csv") as HTMLButtonElement

function toCsv(rows: Reading[]) {
    const header = "utc,cpu_percent,ram_percent,disk_percent,temp_c"
    const body = rows.map(r => [r.utc, r.cpu, r.ram, r.disk, r.temp ?? ""].join(","))
    return [header, ...body].join("\r\n") + "\r\n"
}
const saveButton = byId("save") as HTMLButtonElement
let paused = false
let busy = false
let latest: Sample | undefined

for (const [key, title] of fields) {
    const card = document.createElement("article")
    card.innerHTML = `<h2>${title}</h2><strong id="${key}">—</strong><progress id="${key}Bar" aria-label="${title}" max="100" value="0"></progress>`
    byId("cards").append(card)
}

function render(sample: Sample) {
    byId("machine").textContent = `${sample.machine} · Çalışma süresi ${Math.floor(sample.uptime / 60)} sa ${sample.uptime % 60} dk`
    for (const [key] of fields) {
        const value = sample[key]
        const suffix = key === "temp" ? " °C" : "%"
        byId(key).textContent = value === null ? "—" : value.toFixed(1) + suffix
        const bar = byId(key + "Bar") as HTMLProgressElement
        bar.hidden = value === null
        bar.value = value ?? 0
    }
    const {cpu, ram, disk, temp} = sample
    readings.push({utc: new Date().toISOString(), cpu, ram, disk, temp})
    if (readings.length > 60) readings.shift()
    drawHistory()
}

const metric = byId("metric") as HTMLSelectElement
metric.onchange = drawHistory

function drawHistory() {
    const index = fields.findIndex(([key]) => key === metric.value)
    const [key, label] = fields[Math.max(0, index)]
    const series = readings.map(r => r[key])
    const values = series.filter((v): v is number => v !== null)
    const ctx = canvas.getContext("2d")!
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    if (!values.length) {
        byId("trend").textContent = label + " · Ölçüm yok"
        return
    }
    const avg = values.reduce((a,b) => a+b, 0) / values.length
    const fmt = (v: number) => key === "temp" ? v.toFixed(1) + " °C" : "%" + v.toFixed(1)
    const ordered = [...values].sort((a,b) => a-b)
    const p95 = ordered[Math.ceil(values.length * .95) - 1]
    const missing = readings.length - values.length
    byId("trend").textContent = label + " · " + values.length + " ölçüm · Ortalama " +
        fmt(avg) + " · En yüksek " + fmt(Math.max(...values)) + " · P95 " + fmt(p95) +
        (missing ? " · Eksik " + missing : "")
    const low = Math.min(0, ...values)
    const high = Math.max(100, ...values)
    series.forEach((value, i) => {
        if (value === null) return
        ctx.fillStyle = value >= p95 ? "#edbc72" : "#72cbbd"
        const height = Math.max(2, (value-low) / (high-low) * canvas.height)
        ctx.fillRect(i * 15, canvas.height - height, 11, height)
    })
}

async function refresh() {
    if (paused || busy) return
    busy = true
    try {
        const response = await fetch("/stats", {signal: AbortSignal.timeout(4500)})
        if (!response.ok) throw new Error()
        const sample: Sample = await response.json()
        if (paused) return
        if (![sample.cpu, sample.ram, sample.disk, sample.uptime].every(Number.isFinite)
            || (sample.temp !== null && !Number.isFinite(sample.temp))) throw new Error("Invalid sample")
        render(sample)
        latest = sample
        saveButton.disabled = csvButton.disabled = false
        byId("status").textContent = "Son ölçüm " + new Date().toLocaleTimeString("tr-TR")
    } catch {
        if (!paused) byId("status").textContent = "Bağlantı kesildi · yeniden deneniyor"
    } finally {
        busy = false
    }
}

byId("pause").onclick = () => {
    paused = !paused
    byId("pause").textContent = paused ? "Devam et" : "Duraklat"
    if (paused) byId("status").textContent = "Duraklatıldı"
    else refresh()
}
function save(name: string, file: Blob) {
    const link = document.createElement("a")
    link.href = URL.createObjectURL(file)
    link.download = name
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
saveButton.onclick = () => save("pi-stats.json", new Blob([JSON.stringify(latest, null, 2)], {type: "application/json"}))
csvButton.onclick = () => save("pi-history.csv", new Blob([toCsv(readings)], {type: "text/csv;charset=utf-8"}))
refresh()
setInterval(refresh, 3000)
