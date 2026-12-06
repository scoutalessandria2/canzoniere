<script lang="ts">
	// "Study this song": the primer's tools aimed at one song. Three steps, in
	// the order they are useful: the chords the song needs, the changes it
	// actually asks for, then playing it along with the copilot.
	import ChordTutorialCard from '#lib/components/ChordTutorialCard.svelte';
	import ChordChange from '#lib/components/ChordChange.svelte';
	import StrumTrainer from '#lib/components/StrumTrainer.svelte';
	import { onDestroy, tick } from 'svelte';
	import { loadStudyStep, saveStudyStep, type StudyStep } from '#lib/study.js';

	interface Props {
		category: string;
		slug: string;
		chords: string[]; // the song's chords, as the reader sees them
		changes: { from: string; to: string; count: number }[];
		known: string[];
		// the key shift that leaves no chord to learn, if any
		transpose: number | null;
		ontranspose: (shift: number) => void;
		onknown: (chord: string) => void;
		onplay: () => void;
		onclose: () => void;
	}

	let {
		category,
		slug,
		chords,
		changes,
		known,
		transpose,
		ontranspose,
		onknown,
		onplay,
		onclose
	}: Props = $props();

	const STEPS: { id: StudyStep; label: string }[] = [
		{ id: 'chords', label: '1. Accordi' },
		{ id: 'changes', label: '2. Cambi' },
		{ id: 'play', label: '3. Tutta la canzone' }
	];

	let step = $state<StudyStep>('chords');

	// The step is per song: reload it when the song changes, save it as the
	// reader moves through the panel.
	$effect(() => {
		step = loadStudyStep(category, slug);
	});

	let pair = $state(0);
	const change = $derived(changes[Math.min(pair, changes.length - 1)]);

	const missing = $derived(chords.filter((c) => !known.includes(c)));

	let panel: HTMLElement;

	// Where the panel's head belongs: right under the sticky controls of the
	// song page, which would otherwise cover it.
	function panelTop(): number {
		const controls = document.querySelector('.controls');
		const stuck = controls
			? parseFloat(getComputedStyle(controls).top) + controls.getBoundingClientRect().height
			: 0;
		return Math.max(0, panel.getBoundingClientRect().top + window.scrollY - stuck - 8);
	}

	// Each step has a different height, so changing step leaves the reader
	// somewhere in the middle of the new one and the panel's head has to come
	// back up. The glide is animated frame by frame instead of asking the
	// browser for a smooth scroll: leaving the tall "cambi" step shortens the
	// document by hundreds of pixels, and iOS cuts a native smooth scroll short
	// when that happens. Driving it ourselves also lets the target be recomputed
	// every frame, while the new step is still settling.
	let glide = 0;
	let stopGlide: (() => void) | null = null;

	function glideToPanel() {
		stopGlide?.();
		const from = window.scrollY;
		if (Math.abs(panelTop() - from) < 2) return;

		if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			window.scrollTo(0, panelTop());
			return;
		}

		const ms = Math.min(520, 200 + Math.abs(panelTop() - from) * 0.3);
		let start: number | null = null;

		// A finger or a wheel means the reader took over: leave the page alone.
		const cancel = () => stopGlide?.();
		stopGlide = () => {
			cancelAnimationFrame(glide);
			window.removeEventListener('touchstart', cancel);
			window.removeEventListener('wheel', cancel);
			stopGlide = null;
		};
		window.addEventListener('touchstart', cancel, { passive: true });
		window.addEventListener('wheel', cancel, { passive: true });

		const frame = (now: number) => {
			start ??= now;
			const t = Math.min(1, (now - start) / ms);
			const ease = t < 0.5 ? 2 * t * t : 1 - (2 - 2 * t) ** 2 / 2;
			window.scrollTo(0, from + (panelTop() - from) * ease);
			if (t < 1) glide = requestAnimationFrame(frame);
			else stopGlide?.();
		};
		glide = requestAnimationFrame(frame);
	}

	onDestroy(() => stopGlide?.());

	// The glide starts once the new step is in the page and laid out: its height
	// decides where the panel ends up.
	async function go(next: StudyStep) {
		step = next;
		saveStudyStep(category, slug, next);
		await tick();
		requestAnimationFrame(glideToPanel);
	}
</script>

<div class="panel" bind:this={panel}>
	<div class="head">
		<strong>🎓 Studia questa canzone</strong>
		<button class="close" onclick={onclose} aria-label="Chiudi il percorso di studio">✕</button>
	</div>

	<div class="steps" role="tablist" aria-label="Passi dello studio">
		{#each STEPS as s (s.id)}
			<button
				class="step"
				class:on={step === s.id}
				role="tab"
				aria-selected={step === s.id}
				onclick={() => go(s.id)}
			>
				{s.label}
			</button>
		{/each}
	</div>

	{#if step === 'chords'}
		<p class="lead">
			{#if missing.length === 0}
				Gli accordi di questa canzone li sai già tutti: ripassali una volta corda per corda, poi
				passa ai cambi.
			{:else}
				Questa canzone usa {chords.length}
				{chords.length === 1 ? 'accordo' : 'accordi'}, di cui {missing.length} ancora da imparare.
				Apri le schede una per una: ognuna mostra dove mettere le dita e ti fa provare l'accordo
				col microfono.
			{/if}
		</p>
		{#if missing.length > 0 && transpose !== null}
			{@const shift = transpose}
			<p class="lead">
				Oppure cambia tonalità, così la canzone usa solo accordi che sai già:
				<button class="fix" onclick={() => ontranspose(shift)}>
					{shift > 0 ? 'Alza' : 'Abbassa'} di
					{Math.abs(shift) === 1 ? 'un semitono' : `${Math.abs(shift)} semitoni`}
				</button>
			</p>
		{/if}
		<div class="cards">
			{#each chords as chord, i (chord)}
				<ChordTutorialCard
					{chord}
					subtitle={known.includes(chord) ? 'lo sai già' : 'da imparare'}
					open={i === 0 || (missing.length > 0 && chord === missing[0])}
					onLearned={() => onknown(chord)}
				/>
			{/each}
		</div>
		<div class="nav">
			<button class="next" onclick={() => go('changes')}>Avanti: i cambi →</button>
		</div>
	{:else if step === 'changes'}
		{#if changes.length === 0}
			<p class="lead">
				Questa canzone usa un solo accordo: non ci sono cambi da provare, passa al ritmo qui sotto.
			</p>
		{:else}
			<p class="lead">
				Questi sono i cambi della canzone, in ordine di frequenza. Scegline uno e guarda quali dita
				restano ferme:
			</p>
			<div class="chips" role="group" aria-label="Cambi della canzone">
				{#each changes as c, i (c.from + '>' + c.to)}
					<button
						class="chip"
						class:on={pair === i}
						aria-pressed={pair === i}
						onclick={() => (pair = i)}
					>
						{c.from} → {c.to}
						<span class="count">{c.count}×</span>
					</button>
				{/each}
			</div>
			{#if change}
				<ChordChange {chords} initialFrom={change.from} initialTo={change.to} />
			{/if}
		{/if}
		<p class="lead">
			Poi le pennate a tempo, lentamente: scegli un accordo qui sotto, il metronomo lo suona e tu
			segui le pennate.
		</p>
		<StrumTrainer {chords} initialBpm={60} />
		<div class="nav">
			<button class="back" onclick={() => go('chords')}>← Accordi</button>
			<button class="next" onclick={() => go('play')}>Avanti: tutta la canzone →</button>
		</div>
	{:else}
		<p class="lead">
			Ultimo passo: suonare la canzone dall'inizio alla fine, anche lentamente. Il copilota ti
			mostra l'accordo che stai suonando e il prossimo, e la pagina inizia a scorrere da sola,
			così le mani restano sulla chitarra. La velocità si regola con i pulsanti − e + accanto a
			«Ferma».
		</p>
		<ul class="tips">
			<li>Se il cambio arriva in ritardo, rallenta la canzone, non le dita.</li>
			<li>Alla prima passata canta e suona solo le pennate in giù, una per battito.</li>
			<li>Se un accordo ti blocca sempre nello stesso punto, torna al passo 1 e ripassa quell'accordo.</li>
		</ul>
		<div class="nav">
			<button class="back" onclick={() => go('changes')}>← Cambi</button>
			<button class="next" onclick={onplay}>▶ Suona col copilota</button>
		</div>
	{/if}
</div>

<style>
	.panel {
		border: 1px solid var(--control-border);
		border-radius: var(--radius-lg);
		background: var(--surface);
		padding: var(--space-5) var(--space-6) var(--space-6);
		margin: var(--space-4) 0 var(--space-6);
		font-size: var(--text-md);
	}

	.head {
		display: flex;
		align-items: center;
		gap: var(--space-4);
	}

	.head strong {
		font-size: var(--text-xl);
	}

	.close {
		margin-left: auto;
		font: inherit;
		font-size: var(--text-xl);
		background: none;
		border: none;
		color: var(--muted);
		padding: 2px var(--space-2);
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.steps {
		display: flex;
		gap: var(--space-2);
		margin: var(--space-5) 0;
	}

	.step {
		font: inherit;
		font-size: var(--text-sm);
		font-weight: 500;
		flex: 1 1 0;
		padding: var(--space-3) var(--space-2);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-pill);
		background: transparent;
		color: inherit;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.step.on {
		background: var(--active-bg);
		border-color: var(--active-bg);
		color: var(--active-text);
	}

	.lead {
		margin: var(--space-4) 0;
	}

	.fix {
		font: inherit;
		font-size: var(--text-sm);
		padding: var(--space-1) var(--space-4);
		border: 1px dashed var(--control-border);
		border-radius: var(--radius-pill);
		background: transparent;
		color: inherit;
		cursor: pointer;
	}

	.cards {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}

	.chip {
		font: inherit;
		font-size: var(--text-sm);
		padding: var(--space-2) var(--space-5);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-pill);
		background: transparent;
		color: inherit;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.chip.on {
		background: var(--active-bg);
		border-color: var(--active-bg);
		color: var(--active-text);
	}

	.count {
		color: var(--muted);
		font-size: var(--text-xs);
	}

	.chip.on .count {
		color: inherit;
	}

	.tips {
		margin: var(--space-4) 0;
		padding-left: var(--space-8);
	}

	.tips li {
		margin-bottom: var(--space-2);
	}

	.nav {
		display: flex;
		gap: var(--space-3);
		margin-top: var(--space-6);
	}

	.back,
	.next {
		font: inherit;
		font-size: var(--text-md);
		font-weight: 500;
		padding: var(--space-3) var(--space-6);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-pill);
		background: transparent;
		color: inherit;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.next {
		margin-left: auto;
	}

	.back:active,
	.next:active {
		background: var(--active-bg);
		border-color: var(--active-bg);
		color: var(--active-text);
	}
</style>
