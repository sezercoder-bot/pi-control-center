# Pi Control Center

[MIT License](LICENSE) · Türkçe / English

Raspberry Pi OS ve Linux için yerel izleme paneli. CPU, RAM, disk ve varsa ilk termal bölgenin sıcaklığını gösterir. Geçmişi duraklatabilir ve son ölçümü JSON olarak indirebilirsin.

Local Linux dashboard with 3-second updates, 60 CPU samples and a JSON snapshot download. Uses Python 3.10+ and psutil. The compiled browser script is included.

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
