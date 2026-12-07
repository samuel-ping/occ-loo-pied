#include <ArduinoJson.h>
#include <ESP8266HTTPClient.h>
#include <WiFiClient.h>

#include "ApiClient.h"

// Short timeout: the server can block on its ntfy push, so a timeout means
// "unknown", never "failed". The caller reconciles with a fresh GET.
static const uint16_t HTTP_TIMEOUT_MS = 400;

HTTPClient http;

// Log only on transitions so a down server doesn't spam the console.
static int  lastGetStatus = HTTP_CODE_OK;
static bool parseErrorLogged = false;

ApiClient::ApiClient(const char* u) {
  apiUrl = u;
}

int ApiClient::getOccupied() {
  String payload = getOccupiedRequest();
  if (payload.length() == 0) return -1;  // request failed

  JsonDocument doc;
  DeserializationError error = deserializeJson(doc, payload);
  if (error || doc["occupied"].isNull()) {
    if (!parseErrorLogged) {
      Serial.print(F("GET unusable response: "));
      if (error) {
        Serial.println(error.f_str());
      } else {
        Serial.println(F("missing 'occupied'"));
      }
      parseErrorLogged = true;
    }
    return -1;
  }
  parseErrorLogged = false;

  return doc["occupied"].as<bool>() ? 1 : 0;
}

String ApiClient::getOccupiedRequest() {
  WiFiClient client;
  http.setTimeout(HTTP_TIMEOUT_MS);

  if (!http.begin(client, apiUrl)) {
    if (lastGetStatus != -1) {
      Serial.println(F("GET begin failed"));
      lastGetStatus = -1;
    }
    return "";
  }

  int code = http.GET();
  String payload;

  if (code == HTTP_CODE_OK) {
    payload = http.getString();
  }

  if (code != lastGetStatus) {
    Serial.printf("GET -> %d\n", code);
    lastGetStatus = code;
  }

  http.end();
  return payload;
}

bool ApiClient::setOccupied(bool occupied) {
  JsonDocument doc;
  doc["occupied"] = occupied;

  char payload[32];
  serializeJson(doc, payload, sizeof(payload));

  WiFiClient client;
  http.setTimeout(HTTP_TIMEOUT_MS);

  if (!http.begin(client, apiUrl)) {
    Serial.println(F("PUT begin failed"));
    return false;
  }

  http.addHeader("Content-Type", "application/json");

  int code = http.PUT(String(payload));
  Serial.printf("PUT occupied=%d -> %d\n", occupied ? 1 : 0, code);

  bool ok = (code == HTTP_CODE_OK);

  if (ok) {
    // Confirmation is nice-to-have; a 200 is success on its own.
    String body = http.getString();
    JsonDocument resp;
    if (!deserializeJson(resp, body)) {
      JsonVariant value = resp["occupied"];
      if (!value.isNull() && value.as<bool>() != occupied) {
        Serial.println(F("PUT applied a different value"));
        ok = false;
      }
    }
  } else if (code > 0) {
    String body = http.getString();
    if (body.length() > 0) Serial.println(body);
  }

  http.end();
  return ok;
}
