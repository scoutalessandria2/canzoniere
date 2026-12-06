<script lang="ts">
	import { remapChords, type Song, type Line, type Chord } from '@canzoniere/shared/chordpro';
	import { sanitizeChord, isValidChord } from '@canzoniere/shared/chords';

	interface Props {
		song: Song;
		usedChords?: string[];
		// display-only transform for the chord pills (e.g. simplification)
		displayChord?: (chord: string) => string;
	}

	let { song = $bindable(), usedChords = [], displayChord = (c) => c }: Props = $props();

	// only lyric lines take chords; navigation moves across these
	let lyricIdxs = $derived(
		song.lines.map((l, i) => (l.type === 'lyric' ? i : -1)).filter((i) => i >= 0)
	);

	let cursor = $state(0);
	$effect(() => {
		if (cursor >= lyricIdxs.length) cursor = Math.max(0, lyricIdxs.length - 1);
	});

	let lineIdx = $derived(lyricIdxs[cursor]);
	let line = $derived(
		lineIdx === undefined
			? undefined
			: (song.lines[lineIdx] as { type: 'lyric'; text: string; chords: Chord[] })
	);

	// --- chord palette: chords used in the song plus the ones typed in here ---
	let extra: string[] = $state([]);
	let palette = $derived([...usedChords, ...extra.filter((c) => !usedChords.includes(c))]);
	let selected: string | null = $state(null);
	let newChord = $state('');
	let newChordError = $state(false);

	function addToPalette() {
		const v = sanitizeChord(newChord);
		if (v === '') return;
		if (!isValidChord(v)) {
			newChordError = true;
			return;
		}
		if (!palette.includes(v)) extra.push(v);
		selected = v;
		newChord = '';
	}

	// --- drag a chip from the palette onto a character of the line ---
	let textRowEl: HTMLElement | undefined = $state();

	function charWidth(): number {
		const char = textRowEl?.querySelector('.char');
		return char ? char.getBoundingClientRect().width : 11;
	}

	// the position under the pointer, or null when the pointer is far from the line
	function posAt(clientX: number, clientY: number): number | null {
		if (!textRowEl || !line) return null;
		const rect = textRowEl.getBoundingClientRect();
		// generous vertical tolerance: the finger hides the drop target
		if (clientY < rect.top - 60 || clientY > rect.bottom + 30) return null;
		const pos = Math.round((clientX - rect.left) / charWidth());
		return Math.max(0, Math.min(line.text.length, pos));
	}

	let chipDrag: { chord: string; x: number; y: number; moved: boolean } | null = $state(null);
	let dropPos: number | null = $state(null);

	function chipPointerDown(e: PointerEvent, chord: string) {
		(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
		chipDrag = { chord, x: e.clientX, y: e.clientY, moved: false };
	}

	function chipPointerMove(e: PointerEvent) {
		if (!chipDrag) return;
		if (Math.abs(e.clientX - chipDrag.x) + Math.abs(e.clientY - chipDrag.y) > 6)
			chipDrag.moved = true;
		chipDrag.x = e.clientX;
		chipDrag.y = e.clientY;
		if (chipDrag.moved) dropPos = posAt(e.clientX, e.clientY);
	}

	function chipPointerUp(chord: string) {
		if (chipDrag?.moved) {
			if (dropPos !== null && line) {
				line.chords.push({ pos: dropPos, chord });
			}
		} else if (editingIdx !== null && line) {
			// a pill is selected: the tapped chord replaces it
			line.chords[editingIdx].chord = chord;
			editingIdx = null;
		} else {
			// a plain tap arms the chord: the next tap on a character places it
			selected = selected === chord ? null : chord;
		}
		chipDrag = null;
		dropPos = null;
	}

	// tap on a character: move the selected pill there, or place the armed chord
	function placeAt(pos: number) {
		if (!line) return;
		if (editingIdx !== null) {
			line.chords[editingIdx].pos = pos;
			editingIdx = null;
		} else if (selected) {
			line.chords.push({ pos, chord: selected });
		}
	}

	// --- edit/move the pills already on the line (same gestures as the full editor) ---
	let pillDrag: { idx: number; startX: number; startPos: number; moved: boolean } | null = null;

	function pillPointerDown(e: PointerEvent, idx: number) {
		(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
		pillDrag = { idx, startX: e.clientX, startPos: line!.chords[idx].pos, moved: false };
	}

	function pillPointerMove(e: PointerEvent) {
		if (!pillDrag || !line) return;
		const delta = Math.round((e.clientX - pillDrag.startX) / charWidth());
		if (delta !== 0) pillDrag.moved = true;
		line.chords[pillDrag.idx].pos = Math.max(
			0,
			Math.min(line.text.length, pillDrag.startPos + delta)
		);
	}

	function pillPointerUp(idx: number) {
		const wasDrag = pillDrag?.moved;
		pillDrag = null;
		if (!wasDrag) openEditChord(idx);
	}

	// --- selected pill: no text input here, so the phone keyboard stays closed;
	// the palette replaces the chord, a character tap moves it, a button removes it
	let editingIdx: number | null = $state(null);

	function openEditChord(idx: number) {
		editingIdx = editingIdx === idx ? null : idx;
		selected = null;
	}

	function removeChord() {
		if (editingIdx !== null && line) line.chords.splice(editingIdx, 1);
		editingIdx = null;
	}

	// --- inline lyric text editing ---
	let editingText = $state(false);
	let textDraft = $state('');
	let textInputEl: HTMLInputElement | undefined = $state();

	function startTextEdit() {
		if (!line) return;
		textDraft = line.text;
		editingText = true;
		queueMicrotask(() => textInputEl?.focus());
	}

	function commitTextEdit() {
		if (!editingText || !line) return;
		remapChords(line.text, textDraft, line.chords);
		line.text = textDraft;
		editingText = false;
	}

	// pills anchor at their character position, nudged right when they would overlap
	const sortedChords = $derived.by(() => {
		if (!line) return [];
		const sorted = line.chords.map((c, idx) => ({ ...c, idx })).sort((a, b) => a.pos - b.pos);
		let minLeft = 0;
		return sorted.map((c) => {
			const label = displayChord(c.chord);
			const left = Math.max(c.pos, minLeft);
			minLeft = left + label.length * 0.85 + 0.8;
			return { ...c, label, left };
		});
	});

	// compact preview of the neighbouring lines, for context around the current one
	function preview(l: Line | undefined): string {
		if (!l) return '';
		switch (l.type) {
			case 'lyric':
				return l.text;
			case 'comment':
				return l.text;
			case 'chorus_start':
				return '▼ ritornello';
			case 'chorus_end':
				return '▲ fine ritornello';
			case 'tab':
				return '(tablatura)';
			default:
				return '';
		}
	}
</script>

<div class="focus-editor" data-testid="line-mode">
	<div class="palette" data-testid="chord-palette">
		<div class="chips">
			{#if palette.length === 0}
				<span class="palette-hint">Aggiungi un accordo qui a destra, poi trascinalo sul testo</span>
			{/if}
			{#each palette as chord (chord)}
				<button
					class="chip"
					class:selected={selected === chord}
					class:dragging={chipDrag?.chord === chord && chipDrag.moved}
					onpointerdown={(e) => chipPointerDown(e, chord)}
					onpointermove={chipPointerMove}
					onpointerup={() => chipPointerUp(chord)}
					title="Trascina l'accordo sul testo, oppure toccalo e poi tocca una lettera"
					data-testid="palette-chip"
				>
					{displayChord(chord)}
				</button>
			{/each}
		</div>
		<form
			class="add-chord"
			onsubmit={(e) => {
				e.preventDefault();
				addToPalette();
			}}
		>
			<input
				bind:value={newChord}
				oninput={() => (newChordError = false)}
				class:invalid={newChordError}
				placeholder="Nuovo…"
				title={newChordError ? 'Accordo non valido' : 'Aggiungi un accordo all’elenco'}
				data-testid="palette-add-input"
			/>
			<button type="submit" title="Aggiungi all’elenco" data-testid="palette-add">＋</button>
		</form>
	</div>

	{#if !line}
		<p class="hint">
			Nessuna riga di testo. Incolla il testo nella scheda «ChordPro», poi torna qui per aggiungere
			gli accordi riga per riga.
		</p>
	{:else}
		<div class="stage">
			<div class="context" data-testid="context-prev">{preview(song.lines[lineIdx - 1])}</div>

			<div class="focus-line" data-testid="focus-line">
				<div class="chord-row">
					{#each sortedChords as c (c.idx)}
						<span class="chord-anchor" style={`left: ${c.left}ch`}>
							<button
								class="chord-pill"
								class:editing={editingIdx === c.idx}
								title="Tocca per selezionare, trascina per spostare"
								data-testid="focus-pill"
								data-pos={c.pos}
								onpointerdown={(e) => pillPointerDown(e, c.idx)}
								onpointermove={pillPointerMove}
								onpointerup={() => pillPointerUp(c.idx)}
							>
								{c.label}
							</button>
						</span>
					{/each}
				</div>

				{#if editingText}
					<input
						class="text-edit"
						bind:this={textInputEl}
						bind:value={textDraft}
						onkeydown={(e) => {
							if (e.key === 'Enter') commitTextEdit();
							else if (e.key === 'Escape') editingText = false;
						}}
						onblur={commitTextEdit}
						data-testid="focus-text-input"
					/>
				{:else}
					<div class="text-row" bind:this={textRowEl} data-testid="focus-text">
						{#each line.text.split('') as ch, i (i)}
							<button
								class="char"
								class:drop={dropPos === i}
								class:armed={selected !== null || editingIdx !== null}
								data-pos={i}
								onclick={() => placeAt(i)}
								title={selected ? `Inserisci ${selected} qui` : undefined}
							>
								{#if ch === ' '}&nbsp;{:else}{ch}{/if}
							</button>
						{/each}
						<button
							class="char tail"
							class:drop={dropPos === line.text.length}
							class:armed={selected !== null || editingIdx !== null}
							data-pos={line.text.length}
							onclick={() => placeAt(line.text.length)}
							title={selected ? `Inserisci ${selected} a fine riga` : undefined}
						>
							&nbsp;
						</button>
						<button
							class="edit-text"
							onclick={startTextEdit}
							title="Modifica testo"
							data-testid="focus-edit-text"
						>
							✎
						</button>
					</div>
				{/if}
			</div>

			<div class="context" data-testid="context-next">{preview(song.lines[lineIdx + 1])}</div>

			{#if editingIdx !== null && line.chords[editingIdx]}
				<div class="pill-actions" data-testid="pill-actions">
					<strong>{displayChord(line.chords[editingIdx].chord)}</strong>
					<span class="pill-hint">
						per cambiarlo tocca un accordo in alto, per spostarlo tocca una lettera
					</span>
					<button class="remove" onclick={removeChord} data-testid="focus-chord-remove">
						✕ Rimuovi
					</button>
					<button class="cancel" onclick={() => (editingIdx = null)} title="Deseleziona l'accordo">✓ Fatto</button>
				</div>
			{/if}
		</div>

		<div class="nav">
			<span class="counter" data-testid="line-counter">{cursor + 1} / {lyricIdxs.length}</span>
			<button
				class="nav-btn"
				onclick={() => {
					editingIdx = null;
					cursor = Math.max(0, cursor - 1);
				}}
				disabled={cursor === 0}
				title="Riga precedente"
				data-testid="prev-line"
			>
				‹
			</button>
			<button
				class="nav-btn primary"
				onclick={() => {
					editingIdx = null;
					cursor = Math.min(lyricIdxs.length - 1, cursor + 1);
				}}
				disabled={cursor >= lyricIdxs.length - 1}
				title="Riga successiva"
				data-testid="next-line"
			>
				Avanti ›
			</button>
		</div>
	{/if}

	{#if chipDrag?.moved}
		<div class="ghost" style={`left: ${chipDrag.x}px; top: ${chipDrag.y}px`}>
			{displayChord(chipDrag.chord)}
		</div>
	{/if}
</div>

<style>
	.focus-editor {
		background: var(--surface);
		border-radius: var(--radius-md);
		box-shadow: 0 1px 3px var(--shadow-sm);
		padding: var(--space-4) var(--space-5) var(--space-5);
	}
	.palette {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding-bottom: var(--space-3);
		border-bottom: 1px solid var(--border);
	}
	.chips {
		display: flex;
		gap: var(--space-3);
		overflow-x: auto;
		flex: 1;
		padding: var(--space-1) 0;
		-webkit-overflow-scrolling: touch;
	}
	.palette-hint {
		color: var(--faint);
		font-size: var(--text-sm);
		white-space: nowrap;
	}
	.chip {
		flex-shrink: 0;
		border: none;
		border-radius: var(--radius-sm);
		background: var(--accent-bg);
		color: var(--text);
		font-family: 'SF Mono', SFMono-Regular, Menlo, Consolas, monospace;
		font-size: var(--text-xl);
		font-weight: 700;
		padding: var(--space-2) var(--space-4);
		cursor: grab;
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
	}
	.chip.selected {
		background: var(--active-bg);
		color: var(--active-text);
	}
	.chip.dragging {
		opacity: 0.4;
	}
	.add-chord {
		display: flex;
		gap: var(--space-1);
		flex-shrink: 0;
	}
	.add-chord input {
		width: 5.5rem;
		font-family: 'SF Mono', SFMono-Regular, Menlo, Consolas, monospace;
		font-size: var(--text-lg);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-sm);
		padding: var(--space-2) var(--space-3);
		background: var(--surface);
		color: var(--text);
	}
	.add-chord input.invalid {
		border-color: var(--danger);
		background: var(--danger-bg);
	}
	.add-chord button {
		border: none;
		background: var(--border);
		border-radius: var(--radius-sm);
		cursor: pointer;
		font-size: var(--text-xl);
		line-height: 1;
		padding: var(--space-2) var(--space-4);
		color: var(--muted);
	}
	.hint {
		color: var(--faint);
		padding: var(--space-7) 0;
	}
	.stage {
		padding: var(--space-5) 0 var(--space-3);
	}
	.context {
		color: var(--faint);
		font-family: 'SF Mono', SFMono-Regular, Menlo, Consolas, monospace;
		font-size: var(--text-md);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		min-height: 1.3em;
	}
	.focus-line {
		font-family: 'SF Mono', SFMono-Regular, Menlo, Consolas, monospace;
		font-size: var(--text-3xl);
		line-height: 1.3;
		margin: var(--space-2) 0;
		overflow-x: auto;
		padding-bottom: 2px;
	}
	.chord-row {
		position: relative;
		height: 1.5em;
	}
	.chord-anchor {
		position: absolute;
		top: 0.1em;
		z-index: 2;
	}
	.chord-pill {
		display: inline-block;
		background: var(--active-bg);
		color: var(--active-text);
		font-family: inherit;
		font-size: 0.85em;
		font-weight: 700;
		border: none;
		border-radius: var(--radius-xs);
		padding: 0 0.35em;
		margin-left: -0.35em;
		cursor: grab;
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
	}
	.chord-pill.editing {
		outline: 2px solid var(--warning);
		outline-offset: 1px;
	}
	.pill-actions {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		margin-top: var(--space-3);
		padding: var(--space-3) var(--space-4);
		background: var(--surface-alt);
		border: 1px solid var(--border);
		border-radius: var(--radius-md);
		font-size: var(--text-md);
	}
	.pill-actions strong {
		font-family: 'SF Mono', SFMono-Regular, Menlo, Consolas, monospace;
		color: var(--text);
	}
	.pill-hint {
		color: var(--faint);
		font-size: var(--text-xs);
		flex: 1;
		min-width: 0;
	}
	.pill-actions button {
		flex-shrink: 0;
		border: none;
		border-radius: var(--radius-sm);
		cursor: pointer;
		font-size: var(--text-md);
		padding: var(--space-2) var(--space-4);
	}
	.pill-actions .remove {
		background: var(--danger-bg);
		color: var(--danger);
	}
	.pill-actions .cancel {
		background: var(--border);
		color: var(--text);
	}
	.text-row {
		white-space: nowrap;
	}
	.char {
		display: inline-block;
		font: inherit;
		background: none;
		border: none;
		padding: 0;
		margin: 0;
		cursor: pointer;
		width: 1ch;
	}
	.char.armed {
		border-bottom: 2px dotted var(--brand);
	}
	.char.drop {
		background: var(--brand);
		color: var(--header-bg);
		border-radius: 2px;
	}
	.edit-text {
		border: none;
		background: none;
		cursor: pointer;
		color: var(--faint);
		font-size: 1.1em;
		padding: 0 0.2em;
		line-height: 1;
	}
	.text-edit {
		font: inherit;
		width: 100%;
		border: 1px solid var(--active-bg);
		border-radius: var(--radius-xs);
		padding: 1px var(--space-1);
		background: var(--surface);
		color: var(--text);
	}
	.nav {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-3);
		padding-top: var(--space-3);
		border-top: 1px solid var(--border);
	}
	.counter {
		color: var(--faint);
		font-size: var(--text-md);
		margin-right: auto;
	}
	.nav-btn {
		border: none;
		border-radius: var(--radius-md);
		background: var(--border);
		color: var(--text);
		font-size: var(--text-2xl);
		line-height: 1;
		padding: var(--space-4) var(--space-6);
		cursor: pointer;
	}
	.nav-btn.primary {
		background: var(--active-bg);
		color: var(--active-text);
		font-weight: 600;
	}
	.nav-btn:disabled {
		opacity: 0.35;
		cursor: default;
	}
	.ghost {
		position: fixed;
		z-index: 100;
		transform: translate(-50%, -130%);
		background: var(--active-bg);
		color: var(--active-text);
		font-family: 'SF Mono', SFMono-Regular, Menlo, Consolas, monospace;
		font-weight: 700;
		font-size: var(--text-xl);
		border-radius: var(--radius-sm);
		padding: var(--space-1) var(--space-3);
		pointer-events: none;
		box-shadow: 0 3px 10px var(--shadow-lg);
	}
</style>
