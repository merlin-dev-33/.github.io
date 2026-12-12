// Scope-local, network-first app shell. No form submissions or customer data are cached.
const CACHE='store-tools-shell-v2:'+self.registration.scope;
const HOME=new URL('index.html',self.registration.scope).href;
self.addEventListener('install',event=>{event.waitUntil((async()=>{const cache=await caches.open(CACHE);await cache.add(new Request(HOME,{cache:'no-store'}));await self.skipWaiting()})())});
self.addEventListener('activate',event=>{event.waitUntil((async()=>{await caches.delete('store-tools-shell-v1:'+self.registration.scope);await self.clients.claim()})())});
self.addEventListener('fetch',event=>{
 const req=event.request,u=new URL(req.url);
 if(req.method!=='GET'||req.mode!=='navigate'||(u.href!==HOME&&u.href!==self.registration.scope))return;
 event.respondWith((async()=>{const cache=await caches.open(CACHE);try{const res=await fetch(req,{cache:'no-store'});if(res.ok)await cache.put(HOME,res.clone());return res}catch(e){return (await cache.match(HOME))||Response.error()}})());
});
