---
title: Unity
sidebar: { icon: "/images/editor-icons/unity-32.webp" }
---
![Unity](../../public/images/editor-icons/unity-128.png)

Let's set up Unity to count how much time you spend making games!

## Step 1: Sign in to Logbook

Sign in to [Logbook](/) with your Hack Club account.

## Step 2: Install the Logbook agent

Open [Settings → Install keys](/settings#install) in Logbook, press **Get my install command** and run the command on this computer: in a terminal on macOS and Linux, or in PowerShell on Windows. The installer starts the Logbook agent and points `~/.wakatime.cfg` at it, so WakaTime plugins send your time to the agent.

## Step 3: Add the plugin to Unity

There are a few different Unity plugins. But most of them do not work with the Hackatime API. In light of this, **[Daniel-George](https://github.com/Daniel-Geo)** created a fork of **[Vladfaust's plugin](https://github.com/vladfaust/unity-wakatime)** to work with Hackatime. It works with Logbook too, through the agent. Here are the instructions:

1. Open Unity Hub and start a project
2. Go to this GitHub page: **[Unity Hackatime Plugin](https://github.com/Daniel-Geo/unity-hackatime)**
3. Copy this text:  `https://github.com/daniel-geo/unity-hackatime.git#package`
4. Open your Unity project and click on ***Window > Package Management > Package Manager***
5. Click the **plus sign** on the top-left-corner of the screen
6. Select "**Install package from git URL...**"
7. Paste the text you copied earlier
8. Click "**Install**"

After installing, point the plugin at the Logbook agent. The plugin sends your time itself instead of reading `~/.wakatime.cfg`, so it needs the agent's address and your Logbook key:

1. Open your Unity project
2. Go to ***Window > Hackatime***
3. In **API key**, paste your Logbook key: the `api_key` in `~/.wakatime.cfg`, which is also the key in your install command, after `LOGBOOK_API_KEY=`
4. In **API URL**, enter `http://127.0.0.1:47231/api/v1/`. Keep the final `/`: the plugin adds the rest of the address after it
5. Click "**Save Preferences**"
6. **You are done!**


### The plugin tracks these events:

- DidReloadScripts
- EditorApplication.playModeStateChanged
- EditorApplication.contextualPropertyMenu
- EditorApplication.hierarchyWindowChanged
- EditorSceneManager.sceneSaved
- EditorSceneManager.sceneOpened
- EditorSceneManager.sceneClosing
- EditorSceneManager.newSceneCreated


## If something goes wrong

**Can't see your time?** Check that the Logbook agent is running: its status page at http://127.0.0.1:47231 should open. If it doesn't, install the agent again from [Settings → Install keys](/settings#install).

**Plugin not working?** Close Unity and open it again. Or reinstall it using a different method listed on this page: **[Unity Hackatime Plugin](https://github.com/Daniel-Geo/unity-hackatime)**

**Package Manager not working?** Make sure you're connected to the internet.

**Still having trouble?** Read Logbook's [troubleshooting guide](https://docs.logbook.boogles.dev/users/troubleshooting/), or open an issue on [Logbook's GitHub](https://github.com/apneduniya/logbook/issues). Don't paste your Logbook key or install command there.

## What happens next

Start making your game! Your time shows up on your [Logbook dashboard](/) within a few minutes.


**Special thanks to [Daniel-George](https://github.com/Daniel-Geo) for editing the original plugin for use with Hackatime.**
