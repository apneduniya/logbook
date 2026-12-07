import React, { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { breakdownDuration, duration, editorName, parseDate, percent, rangeLabel } from '#lib/format.ts';
import type { Named, Project, Range, Summary, Today } from '#lib/types.ts';

type Week = { start: string; end: string; projects: Summary['projects'] };
interface Props {
	range: Range;
	today: Today;
	summary: Summary;
	projects: Project[];
	projectTimeline: Week[];
	stale: boolean;
	timezone: string;
	onRangeChange: (range: Range) => void;
}

const COLORS = [
	'#713da0',
	'#e94e27',
	'#f2dd53',
	'#3784d1',
	'#184eaa',
	'#377fa2',
	'#eb6b98',
	'#4aaf88'
];
const PROJECT_COLORS = [
	'#61a5fa',
	'#ec6b9a',
	'#fd9b42',
	'#f4c629',
	'#40c988',
	'#33c8dd',
	'#bb78e9'
];
const osName = (name: string) =>
	({ darwin: 'macOS', windows: 'Windows', linux: 'Linux' })[name.toLowerCase()] ?? name;
const projectSeconds = (p: Summary['projects'][number]) =>
	(p.credited_seconds ?? p.seconds) + p.ai_seconds;
const timelineProjectSeconds = (p: Summary['projects'][number]) =>
	Math.max(p.credited_seconds ?? p.seconds, p.seconds) + p.ai_seconds;
const trackedLabels = (summary: Summary) => summary.credited_labels ?? summary.labels;

function tooltipPosition(clientX: number, clientY: number, width: number, height: number) {
	return {
		left: Math.max(8, Math.min(clientX + 14, window.innerWidth - width - 8)),
		top: Math.max(8, Math.min(clientY + 14, window.innerHeight - height - 8))
	};
}

function Panel({
	title,
	meta,
	children,
	className = '',
	style
}: {
	title: string;
	meta?: string;
	children: React.ReactNode;
	className?: string;
	style?: React.CSSProperties;
}) {
	return (
		<section className={`rd-panel ${className}`} style={style}>
			<header className="rd-panel-head">
				<strong>{title}</strong>
				{meta && <span>{meta}</span>}
			</header>
			<div className="rd-panel-body">{children}</div>
		</section>
	);
}

function pieSectorPath(start: number, end: number) {
	const startAngle = (start * 3.6 - 90) * (Math.PI / 180);
	const endAngle = (end * 3.6 - 90) * (Math.PI / 180);
	const point = (angle: number) => [110 + 110 * Math.cos(angle), 110 + 110 * Math.sin(angle)];
	const [x1, y1] = point(startAngle);
	const [x2, y2] = point(endAngle);
	const largeArc = end - start > 50 ? 1 : 0;
	if (end - start >= 99.999) {
		return 'M 110 110 L 110 0 A 110 110 0 1 1 110 220 A 110 110 0 1 1 110 0 Z';
	}
	return `M 110 110 L ${x1} ${y1} A 110 110 0 ${largeArc} 1 ${x2} ${y2} Z`;
}

function PiePanel({
	title,
	meta,
	items,
	selected = '',
	onSelect,
	className = '',
	style,
	formatName = (name: string) => name
}: {
	title: string;
	meta?: string;
	items: Named[];
	selected?: string;
	onSelect?: (name: string) => void;
	className?: string;
	style?: React.CSSProperties;
	formatName?: (name: string) => string;
}) {
	const rows = useMemo(() => {
		const visible = items
			.filter((item) => item.seconds > 0)
			.map((item) => ({ ...item, name: item.name.trim() || 'Unknown' }));
		const head = visible
			.slice(0, 7)
			.map((item, i) => ({ ...item, color: COLORS[i % COLORS.length] }));
		const rest = visible.slice(7).reduce((sum, item) => sum + item.seconds, 0);
		if (rest) head.push({ name: 'Other', seconds: rest, color: '#667085' });
		const total = head.reduce((sum, item) => sum + item.seconds, 0);
		let stop = 0;
		const rows = head.map((item) => {
			const start = stop;
			stop += total > 0 ? (item.seconds / total) * 100 : 0;
			return { ...item, start, end: stop };
		});
		return {
			rows,
			background: rows.length
				? `conic-gradient(${rows
						.map((row) => {
							const color = selected && selected !== row.name
								? `color-mix(in srgb, ${row.color} 28%, #292a35)`
								: row.color;
							return `${color} ${row.start}% ${row.end}%`;
						})
						.join(', ')})`
				: '#292a35'
		};
	}, [items, selected]);
	const [hovered, setHovered] = useState<{
		row: (typeof rows.rows)[number];
		left: number;
		top: number;
	} | null>(null);
	const showRow = (event: React.PointerEvent, row: (typeof rows.rows)[number]) => {
		setHovered({ row, ...tooltipPosition(event.clientX, event.clientY, 250, 64) });
	};
	return (
		<Panel title={title} meta={meta} className={className} style={style}>
			{rows.rows.length === 0 ? (
				<p className="rd-muted">No time in this range.</p>
			) : (
				<div className="rd-pie-layout">
					<div
						className="rd-pie"
						role="img"
						aria-label={rows.rows
							.map(
								(row) =>
									`${formatName(row.name)} ${percent(
										row.seconds,
										rows.rows.reduce((s, x) => s + x.seconds, 0)
									)}%`
							)
							.join(', ')}
						style={{ background: rows.background }}
					>
						<svg className="rd-pie-hit-targets" viewBox="0 0 220 220" aria-hidden="true">
							{rows.rows.map((row) => (
								<path
									key={row.name}
									d={pieSectorPath(row.start, row.end)}
									fill="transparent"
									role="presentation"
									onPointerEnter={(event) => showRow(event, row)}
									onPointerMove={(event) => showRow(event, row)}
									onPointerLeave={() => setHovered(null)}
								/>
							))}
						</svg>
					</div>
					<div className="rd-legend">
						{rows.rows.map((row) => (
							<button
								className="rd-legend-row rd-legend-button"
								type="button"
								key={row.name}
								disabled={row.name === 'Other'}
								aria-pressed={selected === row.name}
								style={{ opacity: selected && selected !== row.name ? 0.55 : 1 }}
								aria-label={
									row.name === 'Other'
										? `Combined smaller categories, ${breakdownDuration(row.seconds)}`
										: selected === row.name
											? `${formatName(row.name)} ${breakdownDuration(row.seconds)}, selected`
											: `Filter by ${formatName(row.name)}, ${breakdownDuration(row.seconds)}`
								}
								onPointerEnter={(event) => showRow(event, row)}
								onPointerMove={(event) => showRow(event, row)}
								onPointerLeave={() => setHovered(null)}
								onClick={() =>
									row.name !== 'Other' &&
									onSelect?.(selected === row.name ? '' : row.name)
								}
							>
								<i style={{ background: row.color }} />
								<span>{formatName(row.name)}</span>
								<b>{breakdownDuration(row.seconds)}</b>
							</button>
						))}
					</div>
				</div>
			)}
			{hovered && typeof document !== 'undefined'
				? createPortal(
						<div
							className="rd-chart-tooltip rd-pie-tooltip"
							role="tooltip"
							style={{ left: hovered.left, top: hovered.top }}
						>
							<i style={{ background: hovered.row.color }} />
							<strong>{formatName(hovered.row.name)}</strong>
							<span>{breakdownDuration(hovered.row.seconds)}</span>
							<small>
								{percent(
									hovered.row.seconds,
									rows.rows.reduce((sum, item) => sum + item.seconds, 0)
								)}% of total
							</small>
						</div>,
						document.body
					)
				: null}
		</Panel>
	);
}

function ProjectsPanel({
	summary,
	projects,
	selected,
	meta,
	range
}: {
	summary: Summary;
	projects: Project[];
	selected: string;
	meta: string;
	range: Range;
}) {
	const sources = new Map(projects.map((project) => [project.name, project]));
	const totalFor = (project: Summary['projects'][number]) =>
		projectSeconds(project) +
		(range === 'all' && project.credited_seconds !== null
			? (sources.get(project.name)?.hackatime_seconds ?? 0)
			: 0);
	const rows = [...summary.projects]
		.filter((p) => !selected || p.name === selected)
		.sort((a, b) => totalFor(b) - totalFor(a))
		.slice(0, 10);
	const maxTime = Math.max(1, ...rows.map(totalFor));
	return (
		<Panel title="Project durations" meta={meta}>
			{rows.length === 0 ? (
				<p className="rd-muted">No project time in this range.</p>
			) : (
				<div className="rd-projects">
					{rows.map((project) => {
						const total = totalFor(project);
						const imported =
							range === 'all' && project.credited_seconds !== null
								? (sources.get(project.name)?.hackatime_seconds ?? 0)
								: 0;
						return (
							<a
								className="rd-project"
								key={project.name}
								href={`/projects/${encodeURIComponent(project.name)}`}
							>
								<span className="rd-project-name">{project.name}</span>
								<strong>{duration(total)}</strong>
								<span
									className="rd-progress"
									aria-label={`${duration(total)} of ${duration(maxTime)}`}
								>
									<i style={{ width: `${(total / maxTime) * 100}%` }} />
								</span>
								{(project.credited_seconds !== null || project.ai_seconds > 0 || imported > 0) && (
									<small>
										{duration(project.credited_seconds)} Logbook · {duration(project.ai_seconds)} AI
										{imported > 0 ? ` · ${duration(imported)} Hackatime` : ''}
									</small>
								)}
							</a>
						);
					})}
				</div>
			)}
			<div className="rd-more">
				<span>
					{rows.length} shown · {projects.length} projects with activity
				</span>
				<a href="/projects">All projects →</a>
			</div>
		</Panel>
	);
}

function Timeline({ weeks }: { weeks: Week[] }) {
	const [hovered, setHovered] = useState<{
		week: (typeof weeks)[number] & {
			segments: { name: string; color: string; seconds: number }[];
			total: number;
		};
		left: number;
		top: number;
	} | null>(null);
	const projectNames = useMemo(() => {
		const totals = new Map<string, number>();
		for (const week of weeks)
			for (const p of week.projects)
				totals.set(p.name, (totals.get(p.name) ?? 0) + timelineProjectSeconds(p));
		return [...totals.entries()]
			.sort((a, b) => b[1] - a[1])
			.slice(0, 7)
			.map(([name]) => name);
	}, [weeks]);
	const rows = weeks.map((week) => {
		const segments = projectNames.map((name, i) => {
			const project = week.projects.find((p) => p.name === name);
			return {
				name,
				color: PROJECT_COLORS[i % PROJECT_COLORS.length],
				seconds: project ? timelineProjectSeconds(project) : 0
			};
		});
		return { ...week, segments, total: segments.reduce((s, item) => s + item.seconds, 0) };
	});
	const maxTime = Math.max(1, ...rows.map((row) => row.total));
	const showWeek = (event: React.PointerEvent<HTMLDivElement>, week: (typeof rows)[number]) => {
		const height = 58 + week.segments.filter((segment) => segment.seconds > 0).length * 24;
		setHovered({ week, ...tooltipPosition(event.clientX, event.clientY, 320, height) });
	};
	return (
		<Panel title="Project timeline" meta="last 12 weeks" className="rd-wide">
			{rows.every((row) => row.total === 0) ? (
				<p className="rd-muted">Project activity will appear here as Logbook records time.</p>
			) : (
				<>
					<div className="rd-timeline-legend">
						{projectNames.map((name, i) => (
							<span key={name}>
								<i style={{ background: PROJECT_COLORS[i % PROJECT_COLORS.length] }} />
								{name}
							</span>
						))}
					</div>
					<div className="rd-timeline">
						<div className="rd-y-axis">
							<span>{duration(maxTime)}</span>
							<span>{duration(maxTime / 2)}</span>
							<span>0m</span>
						</div>
						<div className="rd-plot">
							{[0, 50, 100].map((n) => (
								<i className={`rd-gridline g${n}`} key={n} />
							))}
							{rows.map((week) => (
								<div className="rd-week" key={week.start}>
									<div
										className="rd-stack"
										style={{ height: `${(week.total / maxTime) * 100}%` }}
										aria-label={`${week.start}–${week.end}: ${duration(week.total)} total`}
										onPointerEnter={(event) => showWeek(event, week)}
										onPointerMove={(event) => showWeek(event, week)}
										onPointerLeave={() => setHovered(null)}
									>
										{week.segments.map(
											(segment) =>
												segment.seconds > 0 && (
													<i
														key={segment.name}
														title={`${segment.name}: ${duration(segment.seconds)}`}
														style={{
															height: `${(segment.seconds / week.total) * 100}%`,
															background: segment.color
														}}
													/>
												)
										)}
									</div>
									<span>
										{new Intl.DateTimeFormat('en-IN', {
											month: 'short',
											day: 'numeric',
											timeZone: 'UTC'
										}).format(new Date(`${week.start}T00:00:00Z`))}
									</span>
								</div>
							))}
						</div>
					</div>
						{hovered && typeof document !== 'undefined'
							? createPortal(
									<div
										className="rd-chart-tooltip rd-week-tooltip"
										role="tooltip"
										style={{ left: hovered.left, top: hovered.top }}
									>
										<strong className="rd-tip-title">
											{new Intl.DateTimeFormat('en-IN', {
												month: 'short',
												day: 'numeric',
												timeZone: 'UTC'
											}).format(new Date(`${hovered.week.start}T00:00:00Z`))}
											{' – '}
											{new Intl.DateTimeFormat('en-IN', {
												month: 'short',
												day: 'numeric',
												timeZone: 'UTC'
											}).format(new Date(`${hovered.week.end}T00:00:00Z`))}
										</strong>
										<div className="rd-tip-rows">
											{[...hovered.week.segments]
												.filter((segment) => segment.seconds > 0)
												.sort((a, b) => b.seconds - a.seconds)
												.map((segment) => (
													<div className="rd-tip-row" key={segment.name}>
														<i style={{ background: segment.color }} />
														<span>{segment.name}</span>
														<b>{duration(segment.seconds)}</b>
													</div>
												))}
										</div>
										<div className="rd-tip-total">
											<span>total</span>
											<b>{duration(hovered.week.total)}</b>
										</div>
									</div>,
									document.body
								)
							: null}
				</>
			)}
		</Panel>
	);
}

function CodingRhythm({ buckets }: { buckets: Summary['coding_rhythm'] }) {
	const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
	const fullDays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
	const maxTime = Math.max(1, ...buckets.map((bucket) => bucket.seconds));
	const lookup = new Map(
		buckets.map((bucket) => [`${bucket.weekday}:${bucket.hour}`, bucket.seconds])
	);
	const hours = Array.from({ length: 24 }, (_, hour) => hour);
	const [hovered, setHovered] = useState<{
		day: string;
		range: string;
		seconds: number;
		left: number;
		top: number;
	} | null>(null);
	const hourLabel = (hour: number) => {
		const normalized = hour % 24;
		return `${normalized % 12 || 12} ${normalized < 12 ? 'AM' : 'PM'}`;
	};
	const showCell = (
		event: React.PointerEvent<HTMLElement>,
		weekday: number,
		hour: number,
		seconds: number
	) => {
		setHovered({
			day: fullDays[weekday],
			range: `${hourLabel(hour)}–${hourLabel(hour + 1)}`,
			seconds,
			...tooltipPosition(event.clientX, event.clientY, 260, 42)
		});
	};
	return (
		<Panel title="Coding rhythm" meta="keyboard activity · local time" className="rd-wide">
			{maxTime === 1 ? (
				<p className="rd-muted">Your coding rhythm will appear after time is recorded.</p>
			) : (
				<div className="rd-heat-scroll">
					<div className="rd-hours">
						<span />
						{Array.from({ length: 8 }, (_, i) => i * 3).map((hour) => (
							<span key={hour}>
								{hour === 0
									? '12AM'
									: hour < 12
										? `${hour}AM`
										: hour === 12
											? '12PM'
											: `${hour - 12}PM`}
							</span>
						))}
					</div>
					<div className="rd-heatmap">
						{days.map((day, weekday) => (
							<React.Fragment key={day}>
								<span className="rd-day">{day}</span>
								{hours.map((hour) => {
									const seconds = lookup.get(`${weekday}:${hour}`) ?? 0;
									const opacity = seconds === 0 ? 0.12 : 0.22 + 0.78 * Math.sqrt(seconds / maxTime);
									return (
										<i
											key={hour}
											title={`${fullDays[weekday]} ${hourLabel(hour)}–${hourLabel(hour + 1)} · ${duration(seconds)}`}
											style={{ opacity }}
											onPointerEnter={(event) => showCell(event, weekday, hour, seconds)}
											onPointerMove={(event) => showCell(event, weekday, hour, seconds)}
											onPointerLeave={() => setHovered(null)}
										/>
									);
								})}
							</React.Fragment>
						))}
					</div>
					{hovered && typeof document !== 'undefined'
						? createPortal(
								<div
									className="rd-chart-tooltip rd-rhythm-tooltip"
									role="tooltip"
									style={{ left: hovered.left, top: hovered.top }}
								>
									{hovered.day}, {hovered.range} · <strong>{duration(hovered.seconds)}</strong>
								</div>,
								document.body
							)
						: null}
				</div>
			)}
		</Panel>
	);
}

export default function DashboardView({
	range,
	today,
	summary,
	projects,
	projectTimeline,
	stale,
	timezone,
	onRangeChange
}: Props) {
	const [projectFilter, setProjectFilter] = useState('');
	const [languageFilter, setLanguageFilter] = useState('');
	const [editorFilter, setEditorFilter] = useState('');
	const [osFilter, setOsFilter] = useState('');
	const [categoryFilter, setCategoryFilter] = useState('');
	const [filtersOpen, setFiltersOpen] = useState(false);
	const [projectDurationHeight, setProjectDurationHeight] = useState(0);
	const projectDurationRef = useRef<HTMLDivElement>(null);
	useEffect(() => {
		const element = projectDurationRef.current;
		if (!element) return;
		const resize = new ResizeObserver(() =>
			setProjectDurationHeight(element.getBoundingClientRect().height)
		);
		resize.observe(element);
		setProjectDurationHeight(element.getBoundingClientRect().height);
		return () => resize.disconnect();
	}, []);
	const editors = useMemo(() => {
		const names = new Map<string, number>();
		for (const editor of summary.editors)
			names.set(
				editorName(editor.name),
				(names.get(editorName(editor.name)) ?? 0) + editor.seconds
			);
		return [...names.entries()]
			.filter(([, seconds]) => seconds > 0)
			.map(([name, seconds]) => ({ name, seconds }))
			.sort((a, b) => b.seconds - a.seconds || a.name.localeCompare(b.name));
	}, [summary.editors]);
	const summaryLabels = trackedLabels(summary);
	const todayLabels = trackedLabels(today);
	const importedTime =
		range === 'all' && summary.credited_labels !== null
			? projects.reduce((sum, project) => sum + (project.hackatime_seconds ?? 0), 0)
			: 0;
	const totalTime = summaryLabels.you + summaryLabels.agent + importedTime;
	const trackedToday = todayLabels.you + todayLabels.agent;
	const todayLanguages = today.languages.slice(0, 3).map((item) => item.name);
	const todayEditor = today.editors[0] ? editorName(today.editors[0].name) : '';
	const intro =
		trackedToday > 0
			? `Today, you’ve logged ${duration(trackedToday)}${todayLanguages.length ? ` across ${todayLanguages.join(', ')}` : ''}${todayEditor ? ` using ${todayEditor}` : ''}.`
			: 'No time logged today... but you can change that!';
	const dateMeta = rangeLabel(summary.start, summary.end);
	const streakDays = today.streak.current;
	const streakLongest = today.streak.longest;
	return (
		<main className="rdash">
			<header className="rd-head">
				<div>
					<p className="rd-eyebrow">better late than never</p>
					<h1>
						Keep Track of <span>Your</span> Coding Time
					</h1>
					<p className="rd-intro">{intro}</p>
				</div>
				<div className="rd-head-actions">
					<article className="rd-head-total">
						<span>Total time</span>
						<strong>{duration(totalTime)}</strong>
					</article>
					<button
						className="rd-sort-button"
						type="button"
						aria-expanded={filtersOpen}
						aria-controls="dashboard-sort-menu"
						onClick={() => setFiltersOpen((open) => !open)}
					>
						Sort by <span aria-hidden="true">{filtersOpen ? '⌃' : '⌄'}</span>
					</button>
				</div>
			</header>
			{filtersOpen && (
				<div className="rd-sort-menu" id="dashboard-sort-menu" aria-label="Dashboard filters">
					<label>
						<span>Date range</span>
						<select value={range} onChange={(e) => onRangeChange(e.target.value as Range)}>
							<option value="all">All Time</option>
							<option value="7d">Last 7 days</option>
							<option value="30d">Last 30 days</option>
							<option value="year">Last year</option>
						</select>
					</label>
					<label>
						<span>Project</span>
						<select value={projectFilter} onChange={(e) => setProjectFilter(e.target.value)}>
							<option value="">All projects</option>
							{summary.projects.map((p) => (
								<option key={p.name} value={p.name}>
									{p.name}
								</option>
							))}
						</select>
					</label>
					<label>
						<span>Language</span>
						<select value={languageFilter} onChange={(e) => setLanguageFilter(e.target.value)}>
							<option value="">All languages</option>
							{summary.languages.filter((l) => l.seconds > 0).map((l) => (
								<option key={l.name} value={l.name}>
									{l.name}
								</option>
							))}
						</select>
					</label>
					<label>
						<span>OS</span>
						<select value={osFilter} onChange={(e) => setOsFilter(e.target.value)}>
							<option value="">All operating systems</option>
							{summary.operating_systems.filter((os) => os.seconds > 0).map((os) => (
								<option key={os.name} value={os.name}>
									{osName(os.name)}
								</option>
							))}
						</select>
					</label>
					<label>
						<span>Editor</span>
						<select value={editorFilter} onChange={(e) => setEditorFilter(e.target.value)}>
							<option value="">All editors</option>
							{editors.map((editor) => (
								<option key={editor.name} value={editor.name}>
									{editor.name}
								</option>
							))}
						</select>
					</label>
					<label>
						<span>Category</span>
						<select value={categoryFilter} onChange={(e) => setCategoryFilter(e.target.value)}>
							<option value="">All categories</option>
							{summary.categories.filter((c) => c.seconds > 0).map((c) => (
								<option key={c.name} value={c.name}>
									{c.name}
								</option>
							))}
						</select>
					</label>
					<p className="rd-filter-note">
						Select a chart label to filter that breakdown; select it again to clear the filter.
					</p>
				</div>
			)}
			<div className="rd-grid-2 rd-project-language-row">
				<div className="rd-project-duration-measure" ref={projectDurationRef}>
					<ProjectsPanel
						summary={summary}
						projects={projects}
						selected={projectFilter}
						meta={dateMeta}
						range={range}
					/>
				</div>
				<div
					className="rd-language-editor-stack"
					style={projectDurationHeight ? { height: projectDurationHeight } : undefined}
				>
					<PiePanel
						title="Languages"
						meta="this range"
						items={summary.languages}
						selected={languageFilter}
						onSelect={setLanguageFilter}
						className="rd-stacked-pie-panel"
					/>
					<PiePanel
						title="Editors"
						meta="time breakdown"
						items={editors}
						selected={editorFilter}
						onSelect={setEditorFilter}
						className="rd-stacked-pie-panel"
					/>
				</div>
			</div>
			<Timeline weeks={projectTimeline} />
			<div className="rd-grid-3">
				<PiePanel
					title="Operating systems"
					meta="time breakdown"
					items={summary.operating_systems}
					selected={osFilter}
					onSelect={setOsFilter}
					formatName={osName}
				/>
				<PiePanel
					title="Categories"
					meta="time breakdown"
					items={summary.categories}
					selected={categoryFilter}
					onSelect={setCategoryFilter}
				/>
				<Panel title="Coding streak" meta="15 min a day">
					<div className="rd-streak">
						<strong>
							{streakDays} <small>{streakDays === 1 ? 'day' : 'days'}</small>
						</strong>
						<p>
							Longest streak: {streakLongest} {streakLongest === 1 ? 'day' : 'days'}
						</p>
						<span>Counted coding time builds your streak.</span>
					</div>
				</Panel>
			</div>
			<CodingRhythm buckets={summary.coding_rhythm} />
			<footer className="rd-footer">
				<span role="status">
					{stale
						? 'Couldn’t refresh, showing earlier data. Retrying.'
						: `Showing ${totalTime > 0 ? duration(totalTime) : 'no time'} from ${summary.start} to ${summary.end}`}
				</span>
				<span>Times in {timezone}</span>
			</footer>
		</main>
	);
}
