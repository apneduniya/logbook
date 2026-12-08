// Fields the home reads that older servers don't send. The web deploys apart
// from the server (ADR 0018), so for a while it can talk to a server from
// before the dashboard (main at 9ba9e3a): summaries without
// operating_systems, coding_rhythm or ai_seconds, and projects without
// ai_seconds or the Hackatime split. The home fills them in with "none"
// instead of crashing on them.

import type { Project, Summary } from '#lib/types.ts';

/** A summary (or today's) with every list and agent field present. */
export function withSummaryDefaults<T extends Summary>(s: T): T {
	// The types describe the current server; older ones leave these out.
	const loose = s as Partial<Summary>;
	return {
		...s,
		projects: (loose.projects ?? []).map((p) => ({ ...p, ai_seconds: p.ai_seconds ?? 0 })),
		languages: loose.languages ?? [],
		editors: loose.editors ?? [],
		ai_editors: loose.ai_editors ?? [],
		operating_systems: loose.operating_systems ?? [],
		categories: loose.categories ?? [],
		coding_rhythm: loose.coding_rhythm ?? [],
		days: (loose.days ?? []).map((d) => ({ ...d, ai_seconds: d.ai_seconds ?? 0 }))
	};
}

/** A project with its agent time (0 when the server doesn't say). */
export function withProjectDefaults(p: Project): Project {
	return { ...p, ai_seconds: (p as Partial<Project>).ai_seconds ?? 0 };
}
