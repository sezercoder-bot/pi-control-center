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
const historyValues: number[] = []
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
    historyValues.push(sample.cpu)
    if (historyValues.length > 60) historyValues.shift()
    const ctx = canvas.getContext("2d")!
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    historyValues.forEach((value, index) => {
        ctx.fillStyle = "#edbc72"
        const height = Math.max(2, value * 1.6)
        ctx.fillRect(index * 15, 160 - height, 11, height)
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
        render(sample)
        latest = sample
        saveButton.disabled = false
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
saveButton.onclick = () => {
    const file = new Blob([JSON.stringify(latest, null, 2)], {type: "application/json"})
    const link = document.createElement("a")
    link.href = URL.createObjectURL(file)
    link.download = "pi-stats.json"
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
refresh()
setInterval(refresh, 3000)
