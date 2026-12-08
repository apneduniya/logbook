---
title: Cursor
sidebar: { icon: "/images/editor-icons/cursor-32.webp" }
---
![Cursor](../../public/images/editor-icons/cursor-128.png)

Let's set up Cursor (the AI code editor) to count how much time you spend coding!

## Step 1: Sign in to Logbook

Sign in to [Logbook](/) with your Hack Club account.

## Step 2: Install the Logbook agent

Open [Settings → Install keys](/settings#install) in Logbook, press **Get my install command** and run the command on this computer: in a terminal on macOS and Linux, or in PowerShell on Windows. The installer starts the Logbook agent and points `~/.wakatime.cfg` at it, so WakaTime plugins send your time to the agent.

## Step 3: Add the plugin to Cursor

1. Open Cursor
2. Click the squares icon on the left (Extensions)
3. Type "WakaTime" in the search box
4. Click the **Install** button next to WakaTime
5. Cursor might ask you to restart - click **Reload** if it does

That's it! The plugin will use your settings from Step 2.

## If something goes wrong

**Can't see your time?** Check that the Logbook agent is running: its status page at http://127.0.0.1:47231 should open. If it doesn't, install the agent again from [Settings → Install keys](/settings#install).

**Plugin not working?** Close Cursor and open it again.

**Still having trouble?** Read Logbook's [troubleshooting guide](https://docs.logbook.boogles.dev/users/troubleshooting/), or open an issue on [Logbook's GitHub](https://github.com/apneduniya/logbook/issues). Don't paste your Logbook key or install command there.

## What happens next

Start coding with AI help! Your time shows up on your [Logbook dashboard](/) within a few minutes.
