---
title: Vim
sidebar: { icon: "/images/editor-icons/vim-32.webp" }
---
![Vim](../../public/images/editor-icons/vim-128.png)

Let's set up Vim to count how much time you spend coding!

## Step 1: Sign in to Logbook

Sign in to [Logbook](/) with your Hack Club account.

## Step 2: Install the Logbook agent

Open [Settings → Install keys](/settings#install) in Logbook, press **Get my install command** and run the command on this computer: in a terminal on macOS and Linux, or in PowerShell on Windows. The installer starts the Logbook agent and points `~/.wakatime.cfg` at it, so WakaTime plugins send your time to the agent.

## Step 3: Add the plugin to Vim

### Easy way (with vim-plug)

1. Add this line to your `.vimrc` file:

   ```text
   Plug 'wakatime/vim-wakatime'
   ```

2. Save the file and restart Vim
3. Type `:PlugInstall` in Vim and press Enter

### Simple way (copy and paste)

Copy and paste this into your terminal:

```bash
echo "Plugin 'wakatime/vim-wakatime'" >> ~/.vimrc && vim +PluginInstall
```

That's it! The plugin will use your settings from Step 2.

## If something goes wrong

**Can't see your time?** Check that the Logbook agent is running: its status page at http://127.0.0.1:47231 should open. If it doesn't, install the agent again from [Settings → Install keys](/settings#install).

**Plugin not working?** Close Vim and open it again.

**Don't know how to edit .vimrc?** Type `:e ~/.vimrc` in Vim to open it.

**Still having trouble?** Read Logbook's [troubleshooting guide](https://docs.logbook.boogles.dev/users/troubleshooting/), or open an issue on [Logbook's GitHub](https://github.com/apneduniya/logbook/issues). Don't paste your Logbook key or install command there.

## What happens next

Start coding! Your time shows up on your [Logbook dashboard](/) within a few minutes.
