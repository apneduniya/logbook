---
title: Unreal Engine 4
sidebar: { icon: "/images/editor-icons/unreal-engine-4-32.webp" }
---
![Unreal Engine 4](../../public/images/editor-icons/unreal-engine-4-128.png)

This guide will walk you through setting up **Logbook** to automatically track your game development time in **Unreal Engine 4.27**. This currently only supports Windows systems.

---

## Step 1: Sign in to Logbook and install the agent

Sign in to [Logbook](/) with your Hack Club account. Then open [Settings → Install keys](/settings#install), press **Get my install command** and run the command in PowerShell on this computer. It starts the Logbook agent, which the plugin sends your time to.

## Step 2: Download UE4 WakatimeIntegration plugin

Visit the [GitHub page](https://github.com/ZXMushroom63/WakatimeIntegration) and download the [latest release](https://github.com/ZXMushroom63/WakatimeIntegration/releases/latest). The file name should be something like `WakatimeIntegration.zip`

## Step 3: Install UE4 WakatimeIntegration plugin

1. First, extract `WakatimeIntegration.zip`
2. Inside should be a single folder called `WakatimeIntegration` containing a `.uplugin` file among others.
3. Copy or move this folder to your Unreal Engine 4.27's plugins folder. The default location is `C:\Program Files\Epic Games\UE_4.27\Engine\Plugins\`

## Step 4: Configure API credentials

1. Startup the editor and load into a project
2. Open the Plugins window (`Edit->Plugins...`) and enable `WakatimeIntegration`.
3. Restart the editor when prompted
4. In editor settings (`Edit->Editor Settings...`) find the WakatimeIntegration category (should be under `Plugins` category)
5. Set the Bearer Token to your Logbook key: the `api_key` in `%USERPROFILE%\.wakatime.cfg`, which is also the key in your install command, after `LOGBOOK_API_KEY=`
6. Set the Endpoint to `http://127.0.0.1:47231/api/v1`
7. Set the interval to `30`.
8. You may need to manually enable the plugin for each project you wish to track.

## Troubleshooting
- **Plugin not working?**
  - First thing to try is restarting your editor to ensure the plugin loads correctly
  - If time isn't being checked, check `Output Log` in the engine and look for errors/logs from `Wakatime Integration`
    - `Failed to establish connection to Wakatime endpoint.`: Make sure the endpoint is `http://127.0.0.1:47231/api/v1` and the Logbook agent is running
    - `Heartbeat failed due to invalid API token (401)`: Make sure the token is correct, it is easy to accidentally skip characters when pasting.
    - `Heartbeat accepted with code`: Everything should be working smoothly
    - `Heartbeat failed. Code: *. Response: *`: An unknown error. Look at the logs for more information, or open an issue on [Logbook's GitHub](https://github.com/apneduniya/logbook/issues).
- **Plugin/editor crashing?**
  - This plugin is built for Unreal Engine 4.27, so your editor version may be too old for the prebuilt binaries.
  - If you really need this version, you can try building the plugin from [source](https://github.com/ZXMushroom63/WakatimeIntegration)

## Building for other platforms / versions of UE4
1. Clone or download the [GitHub repo](https://github.com/ZXMushroom63/WakatimeIntegration)
2. In the editor, create a new blank C++ project with minimal settings, targetting Desktop. This can be found under the games category.
    - This may take extra platform dependent setup
3. Inside your project folder, create a `Plugins` folder.
    - `Documents\Unreal Projects\MyProject\` on Windows
4. Move `WakatimeIntegration` (github repo containing `Source` and `.uplugin`) into the new `Plugins` folder.
5. In editor, open the Plugins tab and try to enable `WakatimeIntegration`
6. You should be promped to rebuild the plugin, select 'yes' and wait for the process to complete.
7. Once the build is done, open the plugins tab, search for `WakatimeIntegration`, and select 'package'
8. Package `WakatimeIntegration` to any folder, and wait for the packaging to finish.
9. Resume with `Step 2` in `Part 3: Install UE4 WakatimeIntegration Plugin`

Once the plugin is successfully installed, your Unreal Engine 4 projects should start to appear on your [Logbook dashboard](/)!
