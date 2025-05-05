#!/bin/sh

# Start ngrok in background
ngrok start --config /etc/ngrok/config.yml --all &

# Wait for ngrok to initialize
sleep 5

# Fetch and print the public URL
NGROK_URL=$(curl -s http://localhost:4040/api/tunnels | grep -o '"public_url":"https://[^"]*' | cut -d\" -f4)

if [ -n "$NGROK_URL" ]; then
  echo "🌐 NGROK URL is: $NGROK_URL"
  echo "$NGROK_URL" > /tmp/ngrok-url.txt
else
  echo "❌ Failed to retrieve ngrok URL."
fi

# Prevent container from exiting
tail -f /dev/null
