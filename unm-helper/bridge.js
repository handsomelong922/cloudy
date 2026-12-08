'use strict';
const fs = require('node:fs');
const MARKER = 'CLOUDY_UNM_RESULT=';
const ALLOWED_SOURCES = ['kugou', 'bodian', 'kuwo', 'pyncmd'];

function normalizedRequest(raw) {
  if (!raw || typeof raw !== 'object' || !Number.isSafeInteger(raw.id) || raw.id <= 0 ||
      typeof raw.name !== 'string' || !raw.name.trim()) {
    throw new Error('invalid track metadata');
  }
  const artists = Array.isArray(raw.artists) ? raw.artists : [];
  const requested = Array.isArray(raw.sources) ? raw.sources : ALLOWED_SOURCES;
  const sources = [...new Set(requested.filter(x => ALLOWED_SOURCES.includes(x)))];
  if (!sources.length) throw new Error('no supported sources configured');
  return {
    id: raw.id,
    sources,
    track: {
      id: String(raw.id),
      name: raw.name,
      duration: Number.isSafeInteger(raw.duration) && raw.duration > 0 ? raw.duration : 0,
      album: {
        id: String(raw.album?.id || ''),
        name: typeof raw.album?.name === 'string' ? raw.album.name : '',
      },
      artists: artists.filter(a => a && typeof a.name === 'string' && a.name.trim())
        .map(a => ({ id: String(a.id || ''), name: a.name })),
    },
  };
}
function emit(result) {
  process.stdout.write(MARKER + JSON.stringify(result) + '\n');
}
async function run(resolve = () => require('@unblockneteasemusic/server')) {
  if (process.argv.includes('--self-test')) {
    const match = resolve();
    if (typeof match !== 'function') throw new Error('UNM matcher missing');
    emit({ok: true, selfTest: true});
    return;
  }
  try {
    const req = normalizedRequest(JSON.parse(fs.readFileSync(0, 'utf8')));
    const match = resolve();
    const found = await match(req.id, req.sources, req.track);
    if (!found || typeof found.url !== 'string' || !/^https?:\/\//i.test(found.url)) {
      throw new Error('no playable HTTP audio URL');
    }
    emit({ok: true, source: found.source || '', url: found.url,
      size: Number.isSafeInteger(found.size) ? found.size : 0,
      bitrate: Number.isSafeInteger(found.br) ? found.br : 0});
  } catch (err) {
    emit({ok: false, error: String(err?.message || err).slice(0, 240)});
    process.exitCode = 1;
  }
}
module.exports = {ALLOWED_SOURCES, MARKER, normalizedRequest, run};
if (require.main === module) run();
