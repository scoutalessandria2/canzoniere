<script lang="ts">
	import { resolve } from '$app/paths';
	import { goto, refreshAll } from '$app/navigation';

	let { data } = $props();

	let newTitle = $state('');
	let creating = $state(false);
	let createError = $state('');

	async function create() {
		const title = newTitle.trim();
		if (!title) return;
		creating = true;
		createError = '';
		try {
			const res = await fetch(resolve(`api/setlists`), {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ title })
			});
			if (!res.ok) throw new Error((await res.json()).message ?? res.statusText);
			const { name } = await res.json();
			await goto(resolve(`setlists/${encodeURIComponent(name)}`));
		} catch(e) {
			createError = e instanceof Error ? e.message : String(e);
		} finally {
			creating = false;
		}
	}

	async function remove(name: string, title: string) {
		if (!confirm(`Eliminare la scaletta «${title}»?`)) return;
		const res = await fetch(resolve(`api/setlists/${encodeURIComponent(name)}`), { method: 'DELETE' });
		if (!res.ok) {
			alert(`Non ho potuto eliminare la scaletta «${title}».`);
			return;
		}
		await refreshAll();
	}
</script>

<h2>Scalette</h2>

<form
	class="create"
	onsubmit={(e) => {
		e.preventDefault();
		create();
	}}
>
	<input placeholder="Titolo della nuova scaletta…" bind:value={newTitle} data-testid="new-setlist-title" />
	<button class="btn primary" type="submit" disabled={creating} data-testid="new-setlist-create">
		Crea
	</button>
	{#if createError}<span class="error">{createError}</span>{/if}
</form>

<table data-testid="setlist-table">
	<thead>
		<tr>
			<th>Titolo</th>
			<th>File</th>
			<th>Canzoni</th>
			<th></th>
		</tr>
	</thead>
	<tbody>
		{#each data.setlists as s (s.name)}
			<tr data-testid="setlist-row">
				<td>
					<a href={resolve(`setlists/${encodeURIComponent(s.name)}`)}>{s.title}</a>
				</td>
				<td class="file">{s.name}.json</td>
				<td>{s.count}</td>
				<td class="actions">
					<button class="btn danger" onclick={() => remove(s.name, s.title)}>Elimina</button>
				</td>
			</tr>
		{:else}
			<tr><td colspan="4" class="empty">Nessuna scaletta.</td></tr>
		{/each}
	</tbody>
</table>

<style>
	h2 {
		margin: var(--space-3) 0 var(--space-7);
	}
	.create {
		display: flex;
		gap: var(--space-4);
		align-items: center;
		margin-bottom: var(--space-7);
	}
	.create input {
		flex: 1;
		min-width: 220px;
		padding: var(--space-3) var(--space-5);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-sm);
	}
	.error {
		color: var(--danger);
		font-size: var(--text-md);
	}
	table {
		width: 100%;
		border-collapse: collapse;
		background: var(--surface);
		border-radius: var(--radius-md);
		overflow: hidden;
		box-shadow: 0 1px 3px var(--shadow-sm);
	}
	th,
	td {
		text-align: left;
		padding: var(--space-4) var(--space-5);
		border-bottom: 1px solid var(--border);
		font-size: var(--text-lg);
	}
	th {
		background: var(--surface-alt);
		font-size: var(--text-sm);
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: var(--faint);
	}
	td a {
		color: var(--text);
		font-weight: 600;
		text-decoration: none;
	}
	td a:hover {
		text-decoration: underline;
	}
	.file {
		font-family: monospace;
		font-size: var(--text-md);
		color: var(--muted);
	}
	.actions {
		text-align: right;
	}
	.empty {
		color: var(--faint);
	}
</style>
