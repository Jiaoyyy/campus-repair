import { useEffect, useRef, useState } from 'react';
import { api } from './api';
import { Drawer } from './ui';

type Place = { id: number; alias: string; location: string; version: number };
const path = '/api/me/places';
const list = () => api<{ places: Place[] }>(path);

export function SavedPlaces({ initialLocation, onClose }: { initialLocation: string; onClose: () => void }) {
 const [places, setPlaces] = useState<Place[]>([]);
 const [editing, setEditing] = useState<Place | null>(null);
 const [alias, setAlias] = useState(initialLocation ? '我的宿舍' : ''), [location, setLocation] = useState(initialLocation);
 const [loading, setLoading] = useState(true), [busy, setBusy] = useState(false);
 const [error, setError] = useState(''), [notice, setNotice] = useState('');
 const lock = useRef(false);
 useEffect(() => {
  let active = true;
  list().then(data => { if (active) setPlaces(data.places); })
   .catch(e => { if (active) setError(e.message); })
   .finally(() => { if (active) setLoading(false); });
  return () => { active = false; };
 }, []);
 function edit(place: Place | null) {
  setEditing(place); setAlias(place?.alias ?? ''); setLocation(place?.location ?? '');
  setError(''); setNotice('');
 }
 async function save(remove?: Place) {
  if (lock.current) return;
  const record = remove || editing;
  lock.current = true; setBusy(true); setError(''); setNotice('');
  try {
   await api(record ? path + '/' + record.id : path, {
    method: remove ? 'DELETE' : editing ? 'PUT' : 'POST',
    body: JSON.stringify(remove ? { version: remove.version } : { alias, location, version: editing?.version })
   });
   if (!remove || editing?.id === remove.id) edit(null);
   setNotice(remove ? '已删除地点' : '已保存地点');
  } catch (e) { setError((e as Error).message); }
  try { setPlaces((await list()).places); }
  catch (e) { setError((e as Error).message); }
  finally { lock.current = false; setBusy(false); }
 }
 return <Drawer title="我的常用地点" onClose={() => { if (!lock.current) onClose(); }}>
  <form onSubmit={e => { e.preventDefault(); void save(); }}><fieldset disabled={busy || loading}>
   <label>地点别称<input required value={alias} onChange={e => setAlias(e.target.value)} placeholder="例如：我的宿舍"/></label>
   <label>具体地址<input required value={location} onChange={e => setLocation(e.target.value)} placeholder="楼栋、房间或公共区域"/></label>
   <button className="primary" disabled={!alias.trim() || !location.trim()}>{editing ? '保存修改' : '保存为常用地点'}</button>
   {editing && <button type="button" onClick={() => edit(null)}>取消修改</button>}
  </fieldset></form>
  {error && <p role="alert" className="error">{error}</p>}{notice && <p role="status">{notice}</p>}
  {loading && <p role="status">正在读取地点…</p>}
  {places.map(place => <section key={place.id} className="repair-draft"><h3>{place.alias}</h3><p>{place.location}</p>
   <div className="draft-actions"><button disabled={busy} onClick={() => edit(place)}>修改</button>
    <button disabled={busy} onClick={() => { if (window.confirm('删除“' + place.alias + '”？')) void save(place); }}>删除</button></div>
  </section>)}
 </Drawer>;
}

export function DormMemorySuggestion({ location: supplied, savedOnly, useHere, onConfirmed }: { location: string; savedOnly: boolean; useHere: boolean; onConfirmed: (value:string) => void }) {
 const [location, setLocation] = useState(supplied);
 const [existing, setExisting] = useState<Place | null | undefined>(undefined);
 const [status, setStatus] = useState<'idle' | 'saved' | 'dismissed'>('idle');
 const [error, setError] = useState(''), [busy, setBusy] = useState(false);
 const [revision, setRevision] = useState(0);
 const lock = useRef(false);
 useEffect(() => {
  let active = true;
  setExisting(undefined); setError('');
  list().then(async ({places}) => {
   const saved = places.find(place => place.alias === '我的宿舍') ?? null;
   if (savedOnly && (!saved || places.some(place => ['宿舍','寝室'].includes(place.alias)))) {
    if (active) { setLocation(''); setExisting(null); }
    return;
   }
   const candidate = supplied || saved?.location || (await api<{location:string}>(path + '/dorm-suggestion')).location;
   if (!active) return;
   setLocation(candidate); setExisting(saved);
   if (useHere && saved?.location === candidate) onConfirmed(candidate);
  }).catch(() => { if (active) setError('暂时无法核对已保存的宿舍。'); });
  return () => { active = false; };
 }, [revision,supplied,savedOnly,useHere,onConfirmed]);
 async function confirm() {
  if (lock.current || existing === undefined) return;
  lock.current = true; setBusy(true); setError('');
  try {
   await api(existing ? path + '/' + existing.id : path, {
    method: existing ? 'PUT' : 'POST',
    body: JSON.stringify({alias:'我的宿舍', location, version:existing?.version})
   });
   setStatus('saved'); onConfirmed(location);
  } catch (e) { setError((e as Error).message); }
  finally { lock.current = false; setBusy(false); }
 }
 if (status === 'saved') return <p role="status">已记住我的宿舍：{location}</p>;
 if (status === 'dismissed') return null;
 if (error) return <p role="status">{error} <button type="button" onClick={() => setRevision(v => v + 1)}>重新核对</button></p>;
 if (existing === undefined || !location) return null;
 if (existing?.location === location) return null;
 return <section className="repair-draft" aria-label="宿舍记忆建议">
  <p>{existing ? '把我的宿舍从“' + existing.location + '”更新为“' + location + '”？' : (supplied ? '' : '上次提交的宿舍报修地址是“' + location + '”。') + '以后说“我宿舍”时，使用“' + location + '”？'}</p>
  <div className="draft-actions"><button type="button" disabled={busy} onClick={() => setStatus('dismissed')}>这次跳过</button>
   <button type="button" className="primary" disabled={busy} onClick={() => void confirm()}>{existing ? '确认更新宿舍' : '记住这个地址'}</button></div>
 </section>;
}
