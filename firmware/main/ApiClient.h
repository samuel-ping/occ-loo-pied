#ifndef ApiClient_h
#define ApiClient_h

class ApiClient {
  const char* apiUrl;

  public:
    ApiClient(const char*);

    // Returns 1 = occupied, 0 = free, -1 = unknown (network/parse error).
    int getOccupied();

    // Returns true only on HTTP 200. Timeouts and resets are "unknown".
    bool setOccupied(bool occupied);

  private:
    String getOccupiedRequest();
};

#endif
