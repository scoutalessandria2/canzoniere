import fs from 'node:fs/promises';
import path from 'node:path';
import { serializeSetlist, toSetlist, type Setlist } from '@canzoniere/shared/setlists';

// Setlists live in the repo's scalette/ directory, one <slug>.json file each
// (format in @canzoniere/shared/setlists).
const SETLISTS_DIR = path.resolve(
	process.env.SETLISTS_DIR ?? path.join(process.cwd(), '..', 'scalette')
);

// The slug is the file name without .json, as made by slugify().
const NAME_RE = /^[a-z0-9]+(?:_[a-z0-9]+)*$/;

export interface SetlistListItem {
	name: string;
	title: string;
	count: number;
}

function fileFor(name: string): string {
	if (!NAME_RE.test(name)) throw new Error('nome non valido');
	return path.join(SETLISTS_DIR, name + '.json');
}

async function load(file: string): Promise<Setlist> {
	const content = await fs.readFile(path.join(SETLISTS_DIR, file), 'utf-8');
	let data: unknown;
	try {
		data = JSON.parse(content);
	} catch (e) {
		throw new Error(`${file}: il JSON non è valido (${e instanceof Error ? e.message : e}).`);
	}
	return toSetlist(data, file);
}

export async function listSetlists(): Promise<SetlistListItem[]> {
	const files = (await fs.readdir(SETLISTS_DIR)).filter((f) => f.endsWith('.json'));
	const setlists: SetlistListItem[] = [];
	for (const f of files) {
		const { title, songs } = await load(f);
		setlists.push({ name: f.slice(0, -5), title, count: songs.length });
	}
	setlists.sort((a, b) => a.title.localeCompare(b.title, 'it'));
	return setlists;
}

export async function setlistExists(name: string): Promise<boolean> {
	try {
		await fs.access(fileFor(name));
		return true;
	} catch {
		return false;
	}
}

export async function readSetlist(name: string): Promise<Setlist> {
	return load(path.basename(fileFor(name)));
}

export async function writeSetlist(name: string, setlist: Setlist): Promise<void> {
	await fs.writeFile(fileFor(name), serializeSetlist(setlist), 'utf-8');
}

export async function deleteSetlist(name: string): Promise<void> {
	await fs.unlink(fileFor(name));
}
