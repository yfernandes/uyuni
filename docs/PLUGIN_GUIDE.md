# Uyuni Plugin Development Guide

This guide explains how to develop plugins for Uyuni.

## What is a Plugin?

A plugin is a **separate program** that extends Uyuni's capabilities by implementing one or more "capabilities" via a simple JSON protocol over stdin/stdout.

## Why Plugins?

The core Uyuni engine is **pure** - it has no side effects and doesn't do I/O. This makes it:

- Deterministic
- Fast
- Testable
- Portable

But real-world use cases need I/O:

- Fetching live FX rates from APIs
- Storing results in cloud storage
- Using AI for categorization
- etc.

Plugins provide this extensibility **without polluting the core**.

## Plugin Protocol v0.1

### Transport

- **stdin/stdout** - Simple, universal, language-agnostic
- **Line-delimited JSON** - One JSON object per line

### Message Format

Every message is a JSON object with these fields:

**Request** (engine → plugin):

```json
{
  "version": "0.1",
  "id": "unique-request-id",
  "capability": "fx_rates",
  "method": "GetRates",
  "locale": "pt-BR",
  "params": { /* capability-specific */ }
}
```

**Response** (plugin → engine):

```json
{
  "version": "0.1",
  "id": "same-as-request",
  "ok": true,
  "result": { /* capability-specific */ }
}
```

**Error Response**:

```json
{
  "version": "0.1",
  "id": "same-as-request",
  "ok": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error",
    "details": { /* optional */ }
  }
}
```

## Built-in Capabilities

### fx_rates

Provides exchange rate data.

**Method**: `GetRates`

**Request Params**:

```json
{
  "base": "BRL",
  "symbols": ["USD", "EUR"],
  "at_month": "2025-09"
}
```

**Response Result**:

```json
{
  "base": "BRL",
  "rates": {
    "USD": 5.6,
    "EUR": 6.1
  },
  "as_of": "2025-09"
}
```

### i18n (future)

Provides localized strings.

### tax_calculation

Delegates tax calculation for an income cashflow to a plugin.

**Method**: `CalculateTax`

The engine sends the income amount in the base currency, annual revenue context, and an opaque `params` map from the config. See `plugins/tax-br-pj` for the current first-party implementation.

### storage (future)

Provides persistence.

## Writing a Plugin

### 1. Choose Your Language

Plugins can be written in **any language** that can:

- Read from stdin
- Write to stdout
- Parse and generate JSON

Examples: Go, Python, JavaScript, Rust, Shell script, etc.

### 2. Implement the Protocol

Pseudocode:

```python
while True:
    line = read_line_from_stdin()
    request = json.parse(line)

    if request.capability == "fx_rates" and request.method == "GetRates":
        result = get_fx_rates(request.params)
        response = {
            "version": "0.1",
            "id": request.id,
            "ok": True,
            "result": result
        }
    else:
        response = {
            "version": "0.1",
            "id": request.id,
            "ok": False,
            "error": {
                "code": "UNKNOWN_METHOD",
                "message": f"Unknown method: {request.method}"
            }
        }

    write_line_to_stdout(json.stringify(response))
```

### 3. Register in Config

Add to your YAML config:

```yaml
plugins:
  - id: "fx.live"
    command: "/path/to/your/plugin"
    args: []
    capabilities:
      - "fx_rates"
```

## Example: FX Rate Plugin in Python

```python
#!/usr/bin/env python3
import sys
import json
import requests

def get_fx_rates(params):
    base = params["base"]
    symbols = params["symbols"]
    at_month = params["at_month"]

    # Call external API (example)
    response = requests.get(
        f"https://api.exchangerate.host/latest?base={base}&symbols={','.join(symbols)}"
    )
    data = response.json()

    return {
        "base": base,
        "rates": data["rates"],
        "as_of": at_month
    }

def main():
    for line in sys.stdin:
        request = json.loads(line)

        try:
            if request["capability"] == "fx_rates" and request["method"] == "GetRates":
                result = get_fx_rates(request["params"])
                response = {
                    "version": "0.1",
                    "id": request["id"],
                    "ok": True,
                    "result": result
                }
            else:
                raise ValueError(f"Unknown method: {request['method']}")

        except Exception as e:
            response = {
                "version": "0.1",
                "id": request["id"],
                "ok": False,
                "error": {
                    "code": "INTERNAL_ERROR",
                    "message": str(e)
                }
            }

        print(json.dumps(response), flush=True)

if __name__ == "__main__":
    main()
```

Make it executable:

```bash
chmod +x fx-plugin.py
```

Register it:

```yaml
plugins:
  - id: "fx.python"
    command: "./fx-plugin.py"
    capabilities:
      - "fx_rates"
```

## Best Practices

1. **Always flush stdout** after writing a response
2. **Validate input** - check required fields
3. **Handle errors gracefully** - return proper error responses
4. **Log to stderr** - stdout is for protocol only
5. **Support locale** - use the `locale` field if applicable
6. **Be stateless** - treat each request independently
7. **Fail fast** - if you can't handle a request, return error immediately

## Testing Your Plugin

Test manually:

```bash
echo '{"version":"0.1","id":"1","capability":"fx_rates","method":"GetRates","locale":"en-US","params":{"base":"BRL","symbols":["USD"],"at_month":"2025-09"}}' | ./your-plugin
```

Expected output:

```json
{"version":"0.1","id":"1","ok":true,"result":{"base":"BRL","rates":{"USD":5.6},"as_of":"2025-09"}}
```

## Future Protocol Extensions

Future versions may add:

- Bidirectional streaming
- Binary protocol (protobuf/msgpack)
- HTTP/gRPC transports
- Authentication/authorization

But v0.1 keeps it simple: stdin/stdout + JSON.

## Questions?

See the first-party plugin directories for more examples:

- [`plugins/fx-awesomeapi`](../plugins/fx-awesomeapi/) - FX rates from AwesomeAPI
- [`plugins/fx-static`](../plugins/fx-static/) - Static FX reference plugin
- [`plugins/tax-br-pj`](../plugins/tax-br-pj/) - Brazilian PJ/Simples Nacional tax plugin
