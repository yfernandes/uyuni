# fx-awesomeapi Plugin

A YAMLANG plugin that provides live and historical foreign exchange rates using the free [AwesomeAPI](https://economia.awesomeapi.com.br) service.

## What it does

This plugin fetches real-time and historical exchange rates for YAMLANG's multi-currency projections. It implements the `fx_rates.GetRates` capability via YAMLANG's standard plugin protocol.

**Features:**
- Live rates for current/future months
- Historical rates for past months
- In-memory rate caching to reduce API calls
- No external dependencies (stdlib only)
- Thread-safe design

## Building

```bash
cd examples/plugins/fx-awesomeapi
go build -o fx-awesomeapi main.go provider.go cache.go
```

Or from project root:
```bash
go build -o examples/plugins/fx-awesomeapi/fx-awesomeapi ./examples/plugins/fx-awesomeapi
```

## Configuration

Add to your YAML config under `plugins:`:

```yaml
plugins:
  - id: "fx.live"
    command: "./examples/plugins/fx-awesomeapi/fx-awesomeapi"
    capabilities:
      - "fx_rates"
```

With optional API key (for higher rate limits):

```bash
export AWESOMEAPI_KEY=your_api_key_here
./fx-awesomeapi
```

Or pass via environment when invoking YAMLANG:

```bash
AWESOMEAPI_KEY=your_key yamlang-cli run config.yaml
```

## How it works

### Current/Future Months
For months >= current (YYYY-MM), uses the live endpoint:
```
GET https://economia.awesomeapi.com.br/json/last/USD-BRL,EUR-BRL
```

Response:
```json
{
  "USDBRL": {"bid": "5.73", "ask": "5.74", ...},
  "EURBRL": {"bid": "6.10", "ask": "6.11", ...}
}
```

The plugin extracts the `bid` (best buy) price as the exchange rate.

### Historical Months
For months < current (YYYY-MM), uses the daily endpoint:
```
GET https://economia.awesomeapi.com.br/json/daily/USD-BRL/1?start_date=20250901&end_date=20250930
```

Response is an array of daily entries:
```json
[
  {"bid": "5.73", "ask": "5.74", "date": "2025-09-30", ...},
  {"bid": "5.71", "ask": "5.72", "date": "2025-09-29", ...}
]
```

The plugin uses the first entry (most recent in the range).

### Caching
Rates are cached by `base/symbol/month` to avoid redundant API calls within a single YAMLANG run.

## Protocol

### Request
```json
{
  "version": "0.1",
  "id": "req-001",
  "capability": "fx_rates",
  "method": "GetRates",
  "locale": "pt-BR",
  "params": {
    "base": "BRL",
    "symbols": ["USD", "EUR"],
    "at_month": "2025-09"
  }
}
```

### Success Response
```json
{
  "version": "0.1",
  "id": "req-001",
  "ok": true,
  "result": {
    "base": "BRL",
    "rates": {
      "USD": 5.73,
      "EUR": 6.10
    },
    "as_of": "2025-09"
  }
}
```

### Error Response
```json
{
  "version": "0.1",
  "id": "req-001",
  "ok": false,
  "error": {
    "code": "fetch_error",
    "message": "failed to fetch rates: HTTP 429: rate limit exceeded"
  }
}
```

## Testing Manually

```bash
# Build the plugin
go build -o fx-awesomeapi main.go provider.go cache.go

# Test with echo
echo '{"version":"0.1","id":"1","capability":"fx_rates","method":"GetRates","locale":"en-US","params":{"base":"BRL","symbols":["USD","EUR"],"at_month":"2025-09"}}' | ./fx-awesomeapi
```

Expected output (approximately):
```json
{"version":"0.1","id":"1","ok":true,"result":{"base":"BRL","rates":{"USD":5.73,"EUR":6.10},"as_of":"2025-09"}}
```

## API Key Setup

AwesomeAPI is free but has rate limits. For higher limits, register for an API key at:
https://economia.awesomeapi.com.br/

Then set the `AWESOMEAPI_KEY` environment variable.

## How to Write Your Own Plugin

This plugin is a reference implementation. Here's how to create one in another language:

### Requirements
1. Read line-delimited JSON from stdin
2. For each request, parse it and dispatch on `capability` + `method`
3. Write response JSON (one object per line) to stdout
4. Log to stderr (stdout is reserved for protocol)
5. Handle errors gracefully with proper error responses
6. Support `fx_rates.GetRates` if claiming that capability

### Python Example
```python
#!/usr/bin/env python3
import sys, json
from datetime import datetime

def get_rates(params):
    base = params["base"]
    symbols = params["symbols"]
    at_month = params["at_month"]
    
    # Fetch from your API (example: exchangerate-api.com)
    rates = {}
    for symbol in symbols:
        rates[symbol] = 5.73  # Your rate here
    
    return {
        "base": base,
        "rates": rates,
        "as_of": at_month
    }

def main():
    for line in sys.stdin:
        request = json.loads(line)
        
        if request["capability"] == "fx_rates" and request["method"] == "GetRates":
            try:
                result = get_rates(request["params"])
                response = {
                    "version": "0.1",
                    "id": request["id"],
                    "ok": True,
                    "result": result
                }
            except Exception as e:
                response = {
                    "version": "0.1",
                    "id": request["id"],
                    "ok": False,
                    "error": {
                        "code": "internal_error",
                        "message": str(e)
                    }
                }
        else:
            response = {
                "version": "0.1",
                "id": request["id"],
                "ok": False,
                "error": {
                    "code": "unsupported",
                    "message": f"Unknown method: {request['method']}"
                }
            }
        
        print(json.dumps(response), flush=True)

if __name__ == "__main__":
    main()
```

Make it executable and add to your config:
```yaml
plugins:
  - id: "fx.python"
    command: "./your-plugin.py"
    capabilities:
      - "fx_rates"
```

## Best Practices for Plugin Development

1. **Always flush stdout** - Ensure responses are sent immediately
2. **Validate input** - Check required fields in params
3. **Handle errors gracefully** - Return proper error envelopes, not exceptions
4. **Log to stderr** - Debug logs should go to stderr, never stdout
5. **Be stateless** - Treat each request independently
6. **Support locale** - If applicable, use the `locale` field in requests
7. **Cache intelligently** - Reduce external API calls, but handle stale data

## See Also

- [YAMLANG Plugin Development Guide](../../docs/PLUGIN_GUIDE.md)
- [YAMLANG Multi-Currency Support](../../docs/FX_SUPPORT.md)
- [AwesomeAPI Documentation](https://economia.awesomeapi.com.br)
