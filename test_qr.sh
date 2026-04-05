#!/bin/bash

# Configuration
URL="http://localhost:8080/v1/print"

# JSON payload for the print job
PAYLOAD='{
  "commands": [
    {
      "type": "align",
      "align": "center"
    },
    {
      "type": "text",
      "content": "CentAccess",
      "bold": true
    },
    {
      "type": "text",
      "content": "Access Control Solution"
    },
    {
      "type": "feed",
      "lines": 1
    },
    {
      "type": "qr",
      "content": "https://centaccess.com",
      "align": "center"
    },
    {
      "type": "feed",
      "lines": 1
    },
    {
      "type": "text",
      "content": "Scan for more info"
    },
    {
      "type": "feed",
      "lines": 5
    },
    {
      "type": "cut"
    }
  ]
}'

# Send the print request
echo "Sending print request to $URL..."
curl -X POST "$URL" \
     -H "Content-Type: application/json" \
     -d "$PAYLOAD"

echo -e "\nDone!"
