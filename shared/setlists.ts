// Setlists ("scalette") are the fixed song lists in scalette/: one JSON file
// per setlist, named after its slug (the part of the URL that identifies it).
//
//   { "title": "Messa di Natale", "songs": ["chiesa/gloria.cho", ...] }
//
// Every song is a path relative to canzoni/, in the order it is sung.

export interface Setlist {
	title: string;
	songs: string[];
}

// Checks the parsed content of a setlist file; the error names the file.
export function toSetlist(data: unknown, file: string): Setlist {
	if (typeof data !== 'object' || data === null || Array.isArray(data)) {
		throw new Error(`${file}: il contenuto deve essere un oggetto JSON con i campi "title" e "songs".`);
	}
	const { title, songs } = data as Record<string, unknown>;
	if (typeof title !== 'string' || title.trim() === '') {
		throw new Error(`${file}: manca il titolo della scaletta ("title").`);
	}
	if (!Array.isArray(songs) || !songs.every((s) => typeof s === 'string' && s.trim() !== '')) {
		throw new Error(`${file}: "songs" deve essere un elenco di percorsi di canzoni.`);
	}
	return { title: title.trim(), songs: songs.map((s: string) => s.trim()) };
}

export function serializeSetlist(setlist: Setlist): string {
	return JSON.stringify({ title: setlist.title, songs: setlist.songs }, null, '\t') + '\n';
}
