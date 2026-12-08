// The wait after an install command is made. It returns a stop function, so
// a component can return it from an $effect.

import { invalidate } from '$app/navigation';
import { app, ME } from '#lib/app.svelte.ts';
import { poll } from '#lib/poll.ts';

/** After an install command is made: every 5 s, look for the agent's first upload, then reload the home. */
export function waitForDevice(): () => void {
	return poll(5000, async (alive) => {
		const devices = await app.api.devices();
		if (!alive() || devices.length === 0) return false;
		app.devices = devices;
		await invalidate(ME);
		return true;
	});
}
