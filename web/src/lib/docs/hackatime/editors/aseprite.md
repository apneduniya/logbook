---
title: Aseprite
sidebar: { icon: "/images/editor-icons/aseprite-32.webp" }
---
![Aseprite](../../public/images/editor-icons/aseprite-128.png)

Let's set up Aseprite to count how much time you spend making art!

## Step 1: Sign in to Logbook

Sign in to [Logbook](/) with your Hack Club account.

## Step 2: Install the Logbook agent

Open [Settings → Install keys](/settings#install) in Logbook, press **Get my install command** and run the command on this computer: in a terminal on macOS and Linux, or in PowerShell on Windows. The installer starts the Logbook agent and points `~/.wakatime.cfg` at it, so WakaTime plugins send your time to the agent.

## Step 3: Add the plugin to Aseprite

We will be using a community plugin, which works with Logbook through the agent. Thanks to the creator: **[espcaa](https://github.com/espcaa)** who created this plugin to work with Hackatime. Here are the instructions:

1. Go to this GitHub page: **[Wakatime-Aseprite](https://github.com/espcaa/wakatime-aseprite)**
2. Download the latest release from the **releases page**
3. Open Aseprite
4. Open your settings menu (`Ctrl + K` on Windows/Linux or `⌘ + ,` on macOS or **Edit > Preferences**)
5. Go to **Extensions** & add an extension with the file you just downloaded

The plugin runs wakatime-cli, which reads the global `.wakatime.cfg` file in your home directory. The Logbook installer set it up in Step 2. Check that it has these two lines:

```ini
[settings]
api_url = http://127.0.0.1:47231/api/v1
api_key = YOUR_LOGBOOK_KEY
```

`YOUR_LOGBOOK_KEY` is the key in your install command, after `LOGBOOK_API_KEY=`. If a line is missing or different, set it back as shown, or get a new install command from [Settings → Install keys](/settings#install) and run it again.

### Naming your projects
To ensure your canvas displays correctly on your Logbook dashboard: 
* Go to **Home > ☰ > Set Project Name** 
* You'll need to do this each time you start a project for it to track correctly in Logbook.


## If something goes wrong

**Can't see your time?** Check that the Logbook agent is running: its status page at http://127.0.0.1:47231 should open. If it doesn't, install the agent again from [Settings → Install keys](/settings#install).

**Plugin not working?** Make sure your `.wakatime.cfg` file has the `api_url` and `api_key` shown above

**Still having trouble?** Read Logbook's [troubleshooting guide](https://docs.logbook.boogles.dev/users/troubleshooting/), or open an issue on [Logbook's GitHub](https://github.com/apneduniya/logbook/issues). Don't paste your Logbook key or install command there.

## What happens next

Start drawing! Your time shows up on your [Logbook dashboard](/) within a few minutes.


**Special thanks to [espcaa](https://github.com/espcaa) for creating the plugin for use with Hackatime.**
