<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { loadKnownChords, saveKnownChords, chordUsage, classify } from '#lib/known-chords.js';
	import ChordDiagram from '@canzoniere/shared/ChordDiagram.svelte';
	import ChordTutorialCard from '#lib/components/ChordTutorialCard.svelte';

	const usage = chordUsage();

	let known = $state<string[]>([]);
	let ready = $state(false);

	onMount(() => {
		known = loadKnownChords();
		ready = true;
	});

	$effect(() => {
		if (!ready) return;
		saveKnownChords(known);
	});

	function toggle(chord: string) {
		known = known.includes(chord) ? known.filter((c) => c !== chord) : [...known, chord];
	}

	const result = $derived(classify(known));

	// first chords for who starts from zero: the most used in the repertoire
	const starters = usage.slice(0, 3).map(({ chord, count }) => ({ chord, count }));
</script>

<svelte:head><title>Cosa posso suonare — Canzoniere Alessandria 2</title></svelte:head>
<nav><a href="{resolve('/')}">← Canzoniere</a></nav>
<h1>Cosa posso suonare</h1>
<p class="intro">
	Segna gli accordi che sai fare: qui sotto trovi quali canzoni puoi già accompagnare, quale
	accordo conviene imparare dopo e dove mettere le dita per suonarlo.
</p>

<details class="guide">
	<summary>Come si legge un diagramma degli accordi</summary>
	<div class="guide-body">
		<div class="guide-figure">
			<ChordDiagram name="Mi" scale={2.6} />
		</div>
		<ul>
			<li>Le linee verticali sono le 6 corde: a sinistra la 6ª (Mi basso, la più grossa), a destra la 1ª (Mi cantino, la più sottile).</li>
			<li>Le linee orizzontali sono le barrette metalliche sul manico: lo spazio tra due barrette è un tasto.</li>
			<li>I pallini pieni indicano dove premere, e il numero dentro indica quale dito usare: 1 indice, 2 medio, 3 anulare, 4 mignolo.</li>
			<li>Un cerchietto sopra una corda vuol dire che va suonata a vuoto, senza premere; una ✕ vuol dire che non va suonata.</li>
			<li>Se accanto al diagramma c'è un numero, la griglia parte da quel tasto invece che dal capotasto.</li>
		</ul>
	</div>
	<p class="guide-tips">
		Premi le corde con la punta delle dita, vicino alla barretta, dalla parte della cassa, e tieni il
		pollice dietro il manico. All'inizio i polpastrelli fanno male: è normale, e il dolore passa in pochi giorni.
	</p>
</details>

<h2>I miei accordi</h2>
<div class="chips">
	{#each usage as { chord, count } (chord)}
		<button
			class="chip"
			class:on={known.includes(chord)}
			onclick={() => toggle(chord)}
			aria-pressed={known.includes(chord)}
			title="Usato in {count} {count === 1 ? 'canzone' : 'canzoni'}"
		>
			{chord}
		</button>
	{/each}
</div>

{#if known.length > 0}
	{#if result.unlocks.length > 0}
		<h2>Quale accordo imparare adesso</h2>
		<div class="tutorials">
			{#each result.unlocks.slice(0, 5) as u, i (u.chord)}
				<ChordTutorialCard
					chord={u.chord}
					subtitle={u.count === 1 ? "rende suonabile un'altra canzone" : `rende suonabili altre ${u.count} canzoni`}
					open={i === 0}
					onLearned={() => toggle(u.chord)}
				/>
			{/each}
		</div>
	{/if}

	<h2>Suonabili subito ({result.playable.length})</h2>
	{#if result.playable.length > 0}
		<ul class="songs">
			{#each result.playable as { song, chords } (song.category + '/' + song.slug)}
				<li>
					<a
						href={resolve(`s/${song.category}/${song.slug}/`)}
					>
						<span class="title">{song.title}</span>
						<span class="detail">{chords.join(' ')}</span>
					</a>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="empty">Ancora nessuna canzone: guarda qui sopra quale accordo ti fa suonare più canzoni.</p>
	{/if}

	<h2>Quasi suonabili: manca un accordo ({result.almost.length})</h2>
	<ul class="songs">
		{#each result.almost as { entry, missing } (entry.song.category + '/' + entry.song.slug)}
			<li>
				<a
					href={resolve(`s/${entry.song.category}/${entry.song.slug}/`)}
				>
					<span class="title">{entry.song.title}</span>
					<span class="detail">manca <strong class="missing">{missing}</strong></span>
				</a>
			</li>
		{/each}
	</ul>

	{#if result.later.length > 0}
		<p class="later">
			Più avanti: {result.later.length === 1 ? 'una canzone' : `${result.later.length} canzoni`} con due o
			più accordi da imparare.
		</p>
	{/if}
{:else if ready}
	<p class="empty">
		Qui sopra tocca gli accordi che sai fare. Non ne sai fare ancora nessuno? Parti da questi: sono
		i più usati in tutto il canzoniere.
	</p>
	<div class="tutorials">
		{#each starters as s, i (s.chord)}
			<ChordTutorialCard
				chord={s.chord}
				subtitle="usato in {s.count} {s.count === 1 ? 'canzone' : 'canzoni'}"
				open={i === 0}
				onLearned={() => toggle(s.chord)}
			/>
		{/each}
	</div>
{/if}

<style>
	nav {
		margin-bottom: var(--space-3);
	}

	nav a {
		text-decoration: none;
		font-size: var(--text-lg);
	}

	h1 {
		font-size: var(--text-4xl);
		margin: 0 0 var(--space-1);
	}

	.intro {
		margin: 0 0 var(--space-5);
		color: var(--muted);
		font-size: var(--text-md);
	}

	h2 {
		font-size: var(--text-lg);
		text-transform: uppercase;
		letter-spacing: 0.05em;
		color: var(--muted);
		margin: var(--space-8) 0 var(--space-4);
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.chip {
		font: inherit;
		font-size: var(--text-lg);
		min-width: 52px;
		padding: var(--space-3) var(--space-4);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-pill);
		background: var(--surface);
		color: inherit;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.chip.on {
		background: var(--active-bg);
		border-color: var(--active-bg);
		color: var(--active-text);
	}

	.tutorials {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.guide {
		margin: 0 0 var(--space-5);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-lg);
		background: var(--surface);
	}

	.guide summary {
		padding: var(--space-4) var(--space-6);
		font-size: var(--text-md);
		font-weight: 500;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.guide-body {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: var(--space-3) var(--space-8);
		padding: 0 var(--space-6);
	}

	.guide-figure {
		flex: 0 0 auto;
	}

	.guide-body ul {
		flex: 1 1 220px;
		margin: 0;
		padding-left: var(--space-8);
		font-size: var(--text-md);
	}

	.guide-body li {
		margin-bottom: var(--space-2);
	}

	.guide-tips {
		margin: var(--space-3) 0 0;
		padding: 0 var(--space-6) var(--space-5);
		font-size: var(--text-sm);
		color: var(--muted);
	}

	.songs {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.songs li {
		border-bottom: 1px solid var(--border);
	}

	.songs a {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-5);
		padding: var(--space-4) var(--space-1);
		text-decoration: none;
		color: inherit;
	}

	.songs .title {
		font-weight: 500;
	}

	.songs .detail {
		font-size: var(--text-sm);
		color: var(--muted);
		text-align: right;
	}

	.missing {
		color: var(--chord);
	}

	.later,
	.empty {
		color: var(--muted);
		font-size: var(--text-md);
	}
</style>
