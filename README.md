# Pi Control Center

[MIT License](LICENSE) · Türkçe / English

Raspberry Pi OS ve Linux için yerel izleme paneli. CPU, RAM, disk ve varsa ilk termal bölgenin sıcaklığını gösterir. Geçmişi duraklatabilir ve son ölçümü JSON olarak indirebilirsin.

Local Linux dashboard with 3-second updates, 60 CPU samples and a JSON snapshot download. The Go service embeds the TypeScript dashboard and reads Linux counters directly. The existing Python service remains an alternative.

```sh
go test ./...
go build -o pi-panel .
./pi-panel
```

Linux üzerinde Go 1.22+ ile derle. ARM64 Raspberry Pi OS için aşağıdaki komutla tek bir çalıştırılabilir dosya üret. Yalnızca bu dosyayı Pi'ye kopyalayıp orada çalıştır.

Cross-compile for 64-bit Raspberry Pi OS from a POSIX shell. Only the binary needs to be copied. The service listens on loopback and reports a missing thermal sensor as JSON null.

```sh
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o pi-panel-arm64 .
```

### Python seçeneği / Python alternative

Run only one service at a time. Both use the same port and JSON fields. The machine name uses Go architecture labels such as arm64 on the Go service.

```sh
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements.txt
.venv/bin/python server.py
```

Aynı cihazdan [paneli aç](http://127.0.0.1:8765). Ekransız Pi için bilgisayardan `ssh -L 8765:127.0.0.1:8765 USER@PI_HOST` ile bağlan. Yer tutucuları kendi kullanıcı ve makine adınla değiştir.

Open the loopback URL on the device or forward the port over your existing SSH connection. Thermal zone 0 depends on the board. Rebuild after editing TypeScript with `npx --package typescript@5.8.3 tsc app.ts --strict --target es2020`.

## Testler / Tests

psutil gerekir. / Install the listed dependency first.

```sh
python3 -m unittest -v
```

## Geçmiş ve dışa aktarma / History and export

Panel son 60 ölçümün CPU ortalamasını ve en yüksek değerini gösterir. Geçmiş CSV düğmesi bu ölçümleri indirir. Duraklatma sırasında geçmiş korunur. Sayfa yenilenince silinir.

CSV uses browser UTC timestamps and includes CPU, RAM, disk percentages and temperature in Celsius. An unavailable temperature is blank. JSON still exports just the latest sample. No history is written to the server. Run the simulated dashboard test with Node.js 20+ from this folder.

~~~sh
node test-panel.mjs
~~~

## Ölçüm seçimi / Switch chart

CPU, bellek, disk ve sıcaklık arasında grafik menüsünden geçiş yap. Duraklatınca da önceki 60 ölçümü inceleyebilirsin. Eksik sıcaklıklar sıfır kabul edilmez.

The gold bars mark values at or above the nearest-rank 95th percentile of available samples. Gaps retain their original time slots. Changing the chart does not change CSV exports. Run `node test-panel.mjs` for simulated readings and missing-sensor coverage.
