# occ-loo-pied

## Hardware

Wemos D1 Mini (ESP8266) + 16-pixel LED ring + TTP223 in toggle mode.

## Setup

In Arduino IDE:

1. In settings, add ESP8266 library in "Additional boards manager URLs": `https://arduino.esp8266.com/stable/package_esp8266com_index.json`
2. Select the board "LOLIN(Wemos) D1 R2 & Mini"
3. Ensure you have the following libraries installed:
  a. `Adafruit NeoPixel`
  b. `ArduinoJson`

## How it works

Server-authoritative, painted optimistically:

- `confirmed` — last value the server reported (polled every 1 s)
- `pending` — a tap not yet confirmed; sticky until the server agrees
- the ring shows `pending` if present, else `confirmed`

Each tap is one edge of the latching sensor and flips the displayed state. It
paints instantly, then `GET`s the server and only `PUT`s when they differ. That
avoids duplicate writes (which panic the server on `false→false` and re-notify
on `true→true`). A timed-out `PUT` is resolved by the next `GET`.

## Ring

| WiFi | state | ring |
|---|---|---|
| connected | free | solid green |
| connected | occupied | solid red |
| disconnected ≥1.5 s | free | blinking amber |
| disconnected ≥1.5 s | occupied | solid red |

Amber means "WiFi down" only. 1.5 s hysteresis both ways; API errors stay silent.

## Timing

debounce 25 ms · poll 1 s · HTTP timeout 400 ms · reconnect nudge 10 s ·
blink 500 ms · brightness 2/255

## API

`GET`/`PUT http://<host>:3333/api/occupied`, body `{"occupied":true|false}`,
`Content-Type: application/json`.

## Build

Fill `arduino_secrets.h` (`SECRET_SSID`, `SECRET_PASSWORD`, and `API_URL` set to
the full `http://<host>:3333/api/occupied` — no trailing slash), then build for
your ESP8266 board (verified with `esp8266:esp8266:nodemcuv2`).
