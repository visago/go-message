# Basic golang-based messenging CLI

Usage: go run go-message.go "Your message here"

Required environment variables:
  USER_ID    - The user/channel/chat ID to send the message to
  TOKEN      - Authentication token for the API

Optional environment variables:
  PLATFORM   - Platform type (slack, discord, telegram) [default: slack]
  API_URL    - Custom API endpoint URL
  BOT_NAME   - Custom Bot Name

Example:
  export USER_ID="C1234567890"
  export TOKEN="xoxb-your-slack-token"
  export PLATFORM="slack"
  go run main.go "Hello, World!"
