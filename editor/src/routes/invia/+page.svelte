<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { online, API_BASE } from '#lib/online.js';
	import { pendingSongs, removePending, clearPending } from '#lib/pending.svelte.js';

	let key = $state('');
	let note = $state('');
	let author = $state('');
	let sending = $state(false);
	let prUrl = $state('');
	let error = $state('');

	onMount(() => {
		key = localStorage.getItem('editor:key') ?? '';
		author = localStorage.getItem('editor:author') ?? '';
	});

	async function send() {
		if (sending || pendingSongs().length === 0 || !key.trim()) return;
		sending = true;
		error = '';
		try {
			let res: Response;
			try {
				res = await fetch(`${API_BASE}/api/songs/batch`, {
					method: 'POST',
					headers: { 'Content-Type': 'application/json', 'X-Editor-Key': key.trim() },
					body: JSON.stringify({
						files: pendingSongs().map((s) => ({ path: s.path, content: s.content })),
						note: note.trim(),
						author: author.trim()
					})
				});
			} catch {
				throw new Error('Non riesco a inviare le modifiche: controlla la connessione e riprova.');
			}
			if (res.status === 401) {
				throw new Error('Password errata.');
			}
			if (res.status === 429) {
				throw new Error('Troppi invii ravvicinati: aspetta un minuto e riprova.');
			}
			if (res.status === 502) {
				throw new Error(
					'Non ho potuto aprire la richiesta di integrazione su GitHub. Le modifiche restano in coda: riprova tra qualche minuto.'
				);
			}
			if (res.status === 503) {
				throw new Error("Non posso inviare le modifiche: sul server manca la password dell'editor.");
			}
			if (!res.ok) {
				throw new Error(`Invio non riuscito (errore ${res.status}).`);
			}
			prUrl = (await res.json() as { pullRequestUrl: string }).pullRequestUrl;
			localStorage.setItem('editor:key', key.trim());
			localStorage.setItem('editor:author', author.trim());
			clearPending();
			note = '';
		} catch (e) {
			error = e instanceof Error ? e.message : 'Invio non riuscito, riprova.';
		} finally {
			sending = false;
		}
	}

	function discard(path: string, title: string) {
		if (confirm(`Scartare le modifiche a «${title}»?`)) removePending(path);
	}

	function formatWhen(ts: number): string {
		return new Date(ts).toLocaleString('it-IT', { dateStyle: 'short', timeStyle: 'short' });
	}

	// Existing songs have a prerendered edit page; songs created on this
	// device reopen from /new via the local queue.
	function editHref(s: { path: string; isNew?: boolean }): string {
		if (s.isNew) return resolve(`new?pending=${encodeURIComponent(s.path)}`);
		const [, category, file] = s.path.split('/');
		return resolve(`edit/${encodeURIComponent(category)}/${encodeURIComponent(file)}`);
	}
</script>

<svelte:head>
	<title>Invia modifiche — Canzoniere Alessandria 2</title>
</svelte:head>

<h2>Invia modifiche</h2>

{#if !online}
	<div class="card">
		<p>
			Questa pagina serve solo nell'editor online: in locale ogni modifica viene salvata subito nei file
			del repository.
		</p>
	</div>
{:else if prUrl}
	<div class="card">
		<p class="done">✅ Modifiche inviate!</p>
		<p>
			Ho aperto una richiesta di integrazione: dopo la revisione, le modifiche verranno pubblicate.
			<a href={prUrl} target="_blank" rel="noopener">Segui la richiesta su GitHub</a>.
		</p>
		<a class="btn" href="{resolve('/')}">Torna alle canzoni</a>
	</div>
{:else if pendingSongs().length === 0}
	<div class="card">
		<p>Nessuna modifica in coda. Apri una canzone, modificala e salvala: la ritrovi qui.</p>
		<a class="btn" href="{resolve('/')}">Vai alle canzoni</a>
	</div>
{:else}
	<div class="card">
		<table data-testid="pending-table">
			<thead>
				<tr>
					<th>Canzone</th>
					<th class="file-col">File</th>
					<th>Ultimo salvataggio</th>
					<th></th>
				</tr>
			</thead>
			<tbody>
				{#each pendingSongs() as s (s.path)}
					<tr>
						<td><a class="song-link" href={editHref(s)}>{s.title}</a></td>
						<td class="file-col"><code>{s.path}</code></td>
						<td class="when">{formatWhen(s.savedAt)}</td>
						<td>
							<button class="btn danger" onclick={() => discard(s.path, s.title)}>Scarta</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>

	<div class="card form">
		<label>
			Il tuo nome (facoltativo)
			<input type="text" bind:value={author} placeholder="Come ti chiami" maxlength="80" />
		</label>
		<label>
			Nota per chi revisiona (facoltativa)
			<input type="text" bind:value={note} placeholder="Cosa hai cambiato e perché" maxlength="300" />
		</label>
		<label>
			Password dell'editor
			<input type="password" bind:value={key} autocomplete="current-password" />
		</label>
		{#if error}
			<p class="error">{error}</p>
		{/if}
		<button
			class="btn primary"
			onclick={send}
			disabled={sending || !key.trim()}
			data-testid="send-pending"
		>
			{sending
				? 'Invio in corso…'
				: `Invia ${pendingSongs().length} ${pendingSongs().length === 1 ? 'modifica' : 'modifiche'}`}
		</button>
	</div>
{/if}

<style>
	h2 {
		margin: var(--space-3) 0 var(--space-7);
	}
	.card {
		background: var(--surface);
		border-radius: var(--radius-md);
		padding: var(--space-7) var(--space-8);
		box-shadow: 0 1px 3px var(--shadow-sm);
		margin-bottom: var(--space-5);
	}
	.card.form {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		max-width: 480px;
		margin-inline: auto;
	}
	.card.form label {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font-size: var(--text-xs);
		color: var(--muted);
	}
	.card.form input {
		font-size: var(--text-lg);
		padding: var(--space-2) var(--space-3);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-sm);
	}
	.done {
		font-weight: 600;
		margin: 0 0 var(--space-3);
	}
	.error {
		margin: 0;
		color: var(--danger);
		font-size: var(--text-lg);
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th,
	td {
		text-align: left;
		padding: var(--space-3) var(--space-4);
		border-bottom: 1px solid var(--border);
		font-size: var(--text-lg);
	}
	th {
		font-size: var(--text-xs);
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: var(--faint);
	}
	code {
		font-size: var(--text-sm);
		color: var(--muted);
		overflow-wrap: anywhere;
	}
	.song-link {
		color: var(--text);
		font-weight: 600;
		text-decoration: none;
	}
	.song-link:hover {
		text-decoration: underline;
	}
	.when {
		white-space: nowrap;
	}

	/* Phones: the file path column goes away (the title identifies the song)
	   so the table never forces a horizontal scroll. */
	@media (max-width: 600px) {
		.file-col {
			display: none;
		}
	}
</style>
