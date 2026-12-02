# Bitrise MCP Server

[![Build Status](https://app.bitrise.io/app/37d1538c-d2d6-4b20-a2cc-78862be22342/status.svg?token=QQWdHofHMTWA2EIkXT4rcA&branch=main)](https://app.bitrise.io/app/37d1538c-d2d6-4b20-a2cc-78862be22342)

MCP Server for the Bitrise API, enabling app management, build operations, artifact management, and more.

## Features

- **Comprehensive API Access**: Access to Bitrise APIs including apps, builds, artifacts, and more.
- **OAuth-based Authentication**: Sign in once with your Bitrise account — no need to copy a Personal Access Token. (PAT-based auth still supported for clients that don't speak MCP OAuth.)
- **Detailed Documentation**: [Well-documented tools with parameter descriptions and output schemas](/docs/tools.md).

## Installation

- **[VS Code](/docs/install-vscode.md)** - Installation for VS Code IDE
- **[GitHub Copilot in other IDEs](/docs/install-other-copilot-ides.md)** - Installation for JetBrains, Visual Studio, Eclipse, and Xcode with GitHub Copilot
- **[Claude Applications](/docs/install-claude.md)** - Installation guide for Claude Desktop and Claude Code CLI
- **[Cursor](/docs/install-cursor.md)** - Installation guide for Cursor IDE, including one-click install from the [Cursor Marketplace](https://cursor.com/marketplace) (this repo doubles as the Cursor plugin via `.cursor-plugin/plugin.json` + `mcp.json`)
- **[Windsurf](/docs/install-windsurf.md)** - Installation guide for Windsurf IDE
- **[Gemini CLI](/docs/install-gemini-cli.md)** - Installation guide for Gemini CLI
- **[OpenAI Codex](/docs/install-codex.md)** - Installation guide for OpenAI Codex (CLI, IDE extension, and desktop app)
- **[AWS Kiro](/docs/install-kiro.md)** - Installation guide for AWS Kiro IDE

## Example prompts

Once connected, you can ask your AI assistant things like:

- "Show me my last failed iOS build and explain why it failed."
- "What's the success rate of my main branch builds over the last week?"
- "Add a new team member to my workspace as an admin."

## Support

For help, questions, or to report an issue, visit the [Bitrise support portal](https://support.bitrise.io/en/).

## Privacy

Use of the Bitrise MCP Server is governed by the [Bitrise Privacy Policy](https://bitrise.io/legal/privacy-policy).
