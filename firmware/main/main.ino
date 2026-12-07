#include <Adafruit_NeoPixel.h>
#include <ESP8266WiFi.h>

#include "ApiClient.h"
#include "arduino_secrets.h"

#define TOUCH_PIN D5
#define LED_PIN D6

// Server-authoritative with an optimistic local paint:
//   confirmed = last value the server reported
//   pending   = local intent not yet confirmed (sticky until confirmed)
// The ring shows pending when present, otherwise confirmed. Every tap is one
// edge of the latching TTP223 output and flips the displayed state.

// --- Hardware --------------------------------------------------------------
const int NUM_PIXELS = 16;
Adafruit_NeoPixel strip(NUM_PIXELS, LED_PIN, NEO_GRB + NEO_KHZ800);

const uint32_t COLOR_RED   = strip.Color(200, 40, 85);  // occupied
const uint32_t COLOR_GREEN = strip.Color(50, 168, 82);  // free
const uint32_t COLOR_AMBER = strip.Color(255, 140, 0);  // free + no WiFi
const int BRIGHTNESS = 2;                               // 255 max

// --- Timing ----------------------------------------------------------------
const unsigned long DEBOUNCE_MS        = 25;
const unsigned long POLL_MS            = 1000;
const unsigned long RECONNECT_NUDGE_MS = 10000;
const unsigned long WIFI_HYSTERESIS_MS = 1500;
const unsigned long BLINK_MS           = 500;

ApiClient apiClient(API_URL);

// --- Logical state ---------------------------------------------------------
bool confirmed  = false;
bool hasPending = false;
bool pending    = false;

// --- Touch (TTP223 in toggle/latching mode) --------------------------------
bool touchRaw    = false;
bool touchStable = false;
unsigned long touchChangedAt = 0;

// --- WiFi ------------------------------------------------------------------
bool wifiRaw = false;
bool wifiUp  = false;  // debounced
unsigned long wifiRawChangedAt = 0;
unsigned long lastReconnectAt  = 0;

// --- Polling / display -----------------------------------------------------
bool pollDue = true;
unsigned long lastPollAt = 0;

bool blinkMode = false;
bool blinkOn   = true;
unsigned long lastBlinkAt = 0;

uint32_t paintedColor = 0xFFFFFFFF;

bool displayedState() {
  return hasPending ? pending : confirmed;
}

void paint(uint32_t color) {
  if (color == paintedColor) return;
  paintedColor = color;
  strip.fill(color, 0, NUM_PIXELS);
  strip.show();
}

void updateDisplay() {
  bool state = displayedState();
  bool wantBlink = !wifiUp && !state;  // free + no WiFi

  if (wantBlink) {
    if (!blinkMode) {
      blinkMode = true;
      blinkOn = true;
      lastBlinkAt = millis();
    } else if (millis() - lastBlinkAt >= BLINK_MS) {
      lastBlinkAt = millis();
      blinkOn = !blinkOn;
    }
  } else {
    blinkMode = false;
  }

  uint32_t color;
  if (wantBlink) {
    color = blinkOn ? COLOR_AMBER : 0;
  } else if (state) {
    color = COLOR_RED;
  } else {
    color = COLOR_GREEN;
  }

  paint(color);
}

void updateWifi() {
  bool connected = (WiFi.status() == WL_CONNECTED);

  if (connected != wifiRaw) {
    wifiRaw = connected;
    wifiRawChangedAt = millis();
  }

  if (wifiRaw != wifiUp && millis() - wifiRawChangedAt >= WIFI_HYSTERESIS_MS) {
    wifiUp = wifiRaw;

    if (wifiUp) {
      pollDue = true;
      Serial.print(F("WiFi connected: "));
      Serial.println(WiFi.localIP());
    } else {
      Serial.println(F("WiFi lost"));
    }
  }
}

void serviceWifi() {
  if (WiFi.status() == WL_CONNECTED) return;

  if (millis() - lastReconnectAt >= RECONNECT_NUDGE_MS) {
    lastReconnectAt = millis();
    WiFi.reconnect();
  }
}

// GET-first, PUT only when the server disagrees. Never sends a duplicate PUT:
// that is what keeps us away from the server's false->false panic and
// true->true re-notification.
bool reconcile() {
  int server = apiClient.getOccupied();
  if (server < 0) return false;  // unknown; retry on the next poll/tap

  bool serverState = (server == 1);

  if (hasPending) {
    if (serverState == pending) {
      confirmed = pending;  // already applied (e.g. a timed-out PUT)
      hasPending = false;
      return true;
    }

    if (apiClient.setOccupied(pending)) {
      confirmed = pending;
      hasPending = false;
      return true;
    }

    return false;  // unknown; keep the intent and retry
  }

  if (serverState != confirmed) {
    confirmed = serverState;  // adopt admin / server-restart changes
    return true;
  }

  return false;
}

void handleTouch() {
  bool raw = digitalRead(TOUCH_PIN) == HIGH;

  if (raw != touchRaw) {
    touchRaw = raw;
    touchChangedAt = millis();
  }

  if (touchRaw == touchStable) return;
  if (millis() - touchChangedAt < DEBOUNCE_MS) return;

  touchStable = touchRaw;

  // One edge = one user toggle. Paint immediately, before any network call.
  pending = !displayedState();
  hasPending = true;
  updateDisplay();

  if (wifiUp) {
    reconcile();
    lastPollAt = millis();
  }
}

void setup() {
  Serial.begin(9600);

  pinMode(TOUCH_PIN, INPUT);
  pinMode(LED_PIN, OUTPUT);

  strip.setBrightness(BRIGHTNESS);
  strip.begin();
  strip.show();

  // The sensor's level at boot is not an edge.
  touchRaw = digitalRead(TOUCH_PIN) == HIGH;
  touchStable = touchRaw;
  touchChangedAt = millis();

  wifiRaw = (WiFi.status() == WL_CONNECTED);
  wifiUp = false;
  wifiRawChangedAt = millis();

  WiFi.persistent(false);
  WiFi.mode(WIFI_STA);
  WiFi.setAutoReconnect(true);
  WiFi.begin(SECRET_SSID, SECRET_PASSWORD);
  lastReconnectAt = millis();

  Serial.println(F("Booting"));
}

void loop() {
  updateWifi();
  serviceWifi();
  handleTouch();

  if (wifiUp && (pollDue || millis() - lastPollAt >= POLL_MS)) {
    pollDue = false;
    lastPollAt = millis();
    reconcile();
  }

  updateDisplay();
  yield();
}
