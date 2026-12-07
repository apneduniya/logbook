---
title: Azure Data Studio
sidebar: { icon: "/images/editor-icons/azure-data-studio-32.webp" }
---
![Azure Data Studio](../../public/images/editor-icons/azure-data-studio-128.png)

Follow these steps to start tracking your coding time in Azure Data Studio with Logbook.

## Step 1: Sign in to Logbook

Sign in to [Logbook](/) with your Hack Club account.

## Step 2: Install the Logbook agent

Open [Settings → Install keys](/settings#install) in Logbook, press **Get my install command** and run the command on this computer: in a terminal on macOS and Linux, or in PowerShell on Windows. The installer starts the Logbook agent and points `~/.wakatime.cfg` at it, so WakaTime plugins send your time to the agent.

## Step 3: Install Azure Data Studio plugin

Follow the detailed plugin installation instructions on the [WakaTime Azure Data Studio page](https://wakatime.com/azure-data-studio).

The WakaTime plugin reads `~/.wakatime.cfg`, so it sends your time to the Logbook agent from Step 2.

## Troubleshooting

- **Not seeing your time?** Check that the Logbook agent is running: its status page at http://127.0.0.1:47231 should open.
- **Plugin not working?** Try restarting Azure Data Studio after installation
- **Still stuck?** Read Logbook's [troubleshooting guide](https://docs.logbook.boogles.dev/users/troubleshooting/), or open an issue on [Logbook's GitHub](https://github.com/apneduniya/logbook/issues). Don't paste your Logbook key or install command there.

## Next steps

Once the agent is running, your time appears on your [Logbook dashboard](/) within a few minutes. Happy coding!
