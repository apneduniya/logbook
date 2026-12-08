# Editor guides from Hackatime

The guides in `editors/` come from Hack Club's Hackatime documentation, [`docs/editors` at `bc3ba23`](https://github.com/hackclub/hackatime/tree/bc3ba238b8f88769432e69bc630966d166a2609a/docs/editors), under the MIT licence in [LICENSE](LICENSE). Their screenshots and editor icons are in `web/static/hackatime-docs`, with the same licence.

We changed them for Logbook:

- **Setup.** Hackatime's account and setup-script steps are now "Sign in to Logbook" and "Install the Logbook agent". The installer points `~/.wakatime.cfg` at the agent (`api_url = http://127.0.0.1:47231/api/v1`, `api_key` = the Logbook key), so every manual step shows exactly those two lines. No guide sends a key or `api_url` to Hackatime.
- **Plugins that skip `~/.wakatime.cfg`** (Unity, Unreal Engine 4) are pointed at the agent's address and the Logbook key.
- **Plugins the agent can't hear** (Acode, Cloud9, CodeTasty, Figma, Onshape, Roblox Studio, Swift Playgrounds) are named as such instead of given steps: they run in a browser or on another device, or send to Hackatime's server.
- **Help** points to Logbook's troubleshooting guide and issues, not to Hackatime's Slack channel or to a person.
- **Credits** to plugin authors are kept as written: they made their plugins for Hackatime, and the plugins work with Logbook through the agent.

`render-hackatime-guide.ts` turns a guide into Markdown, and `render-hackatime-guide.spec.ts` checks every guide against the rules above. Keep a guide's own words when you change it, and run `bun run test` after.
