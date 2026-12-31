"use strict";
function makeDataset(){
 const rooms=[{id:"R1",name:"Auditorium",capacity:120},{id:"R2",name:"Hall A",capacity:90},{id:"R3",name:"Hall B",capacity:60},{id:"R4",name:"Workshop",capacity:40}];
 const slots=[1,2,3,4,5,6];
 const speakers=Array.from({length:12},(_,i)=>({id:"P"+String(i+1).padStart(2,"0"),name:"Speaker "+(i+1),availableSlots:i<4?[1,4]:(i<8?[2,5]:[3,6])}));
 const topics=["Reliable AI Systems","Cloud Architecture","Data Engineering","Secure Software","Human-Centred Design","Applied Machine Learning","Developer Productivity","Distributed Systems","Responsible AI","Observability","Product Engineering","Future of Computing"];
 const sessions=Array.from({length:24},(_,i)=>{const n=i+1;return{id:"S"+String(n).padStart(2,"0"),title:topics[i%12]+(n>12?" — Advanced":" — Foundations"),speakerId:speakers[i%12].id,attendance:[105,78,52,34][i%4]-((i*7)%9),preferredSlot:Math.floor(i/4)+1,prerequisites:n>4?["S"+String(n-4).padStart(2,"0")]:[]};});
 return{rooms,slots,speakers,sessions};
}
function validateInput(d){
 const e=[];if(!d||!Array.isArray(d.rooms)||!Array.isArray(d.slots)||!Array.isArray(d.speakers)||!Array.isArray(d.sessions))return["Dataset must contain rooms, slots, speakers and sessions arrays."];
 for(const [xs,label] of [[d.rooms,"Rooms"],[d.speakers,"Speakers"],[d.sessions,"Sessions"]]){const ids=xs.map(x=>x&&x.id);if(ids.some(x=>!x))e.push(label+" has missing id.");if(new Set(ids).size!==ids.length)e.push(label+" contains duplicate ids.");}
 if(!d.rooms.length||!d.slots.length)e.push("At least one room and slot required.");
 for(const r of d.rooms)if(!(Number.isFinite(r.capacity)&&r.capacity>0))e.push("Invalid capacity for room "+r.id+".");
 const sp=new Set(d.speakers.map(x=>x.id)),si=new Set(d.sessions.map(x=>x.id));
 for(const s of d.sessions){if(!sp.has(s.speakerId))e.push("Unknown speaker for "+s.id+".");if(!(Number.isFinite(s.attendance)&&s.attendance>=0))e.push("Invalid attendance for "+s.id+".");if(!d.slots.includes(s.preferredSlot))e.push("Invalid preferred slot for "+s.id+".");for(const p of s.prerequisites||[]){if(!si.has(p))e.push("Unknown prerequisite "+p+" for "+s.id+".");if(p===s.id)e.push("Self prerequisite for "+s.id+".");}}
 for(const s of d.speakers)if(!Array.isArray(s.availableSlots)||s.availableSlots.some(x=>!d.slots.includes(x)))e.push("Invalid availability for "+s.id+".");
 const by=new Map(d.sessions.map(s=>[s.id,s])),state=new Map();function visit(id){if(state.get(id)===1)return true;if(state.get(id)===2)return false;state.set(id,1);for(const p of by.get(id).prerequisites||[])if(by.has(p)&&visit(p))return true;state.set(id,2);return false;}
 for(const s of d.sessions)if(visit(s.id)){e.push("Prerequisite graph contains a cycle.");break;}return e;
}
function preferenceScore(s,slot,r){return Math.max(0,80-16*Math.abs(slot-s.preferredSlot))+Math.max(0,20-20*(r.capacity-s.attendance)/r.capacity);}
function validateSchedule(d,rows){
 const e=[],by=new Map(d.sessions.map(s=>[s.id,s])),speakers=new Map(d.speakers.map(s=>[s.id,s])),counts=new Map(),rooms=new Set(),spk=new Set(),assigned=new Map();
 for(const a of Array.isArray(rows)?rows:[]){if(!a||!by.has(a.sessionId)){e.push("Unknown or malformed scheduled session.");continue;}counts.set(a.sessionId,(counts.get(a.sessionId)||0)+1);const s=by.get(a.sessionId),r=d.rooms.find(x=>x.id===a.roomId);if(!r)e.push("Unknown room for "+s.id+".");else{if(s.attendance>r.capacity)e.push("Capacity violation for "+s.id+".");const k=a.slot+"|"+a.roomId;if(rooms.has(k))e.push("Room collision at "+k+".");rooms.add(k);}const p=speakers.get(s.speakerId);if(!p||!p.availableSlots.includes(a.slot))e.push("Unavailable speaker for "+s.id+".");const k=a.slot+"|"+s.speakerId;if(spk.has(k))e.push("Speaker clash for "+s.speakerId+" at slot "+a.slot+".");spk.add(k);if(!d.slots.includes(a.slot))e.push("Invalid slot for "+s.id+".");assigned.set(s.id,a);}
 for(const s of d.sessions){const n=counts.get(s.id)||0;if(!n)e.push("Missing session "+s.id+".");if(n>1)e.push("Duplicated session "+s.id+".");}
 for(const s of d.sessions){const a=assigned.get(s.id);if(!a)continue;for(const p of s.prerequisites||[]){const pa=assigned.get(p);if(pa&&pa.slot>=a.slot)e.push("Prerequisite ordering violation: "+p+" must precede "+s.id+".");if(!pa)e.push("Prerequisite "+p+" is not scheduled.");}}
 const score=rows.length===d.sessions.length&&rows.length?rows.reduce((v,a)=>{const s=by.get(a.sessionId),r=d.rooms.find(x=>x.id===a.roomId);return v+(s&&r?preferenceScore(s,a.slot,r):0);},0)/d.sessions.length:0;
 return{feasible:e.length===0,errors:e,score:Number(score.toFixed(2)),scheduled:rows.length};
}
function candidateRooms(d,s){return d.rooms.filter(r=>r.capacity>=s.attendance).sort((a,b)=>preferenceScore(s,1,b)-preferenceScore(s,1,a));}
function canPlace(d,s,slot,room,rows){const p=d.speakers.find(x=>x.id===s.speakerId);if(!p||!p.availableSlots.includes(slot))return false;if(rows.some(a=>a.slot===slot&&(a.roomId===room.id||d.sessions.find(x=>x.id===a.sessionId).speakerId===s.speakerId)))return false;for(const id of s.prerequisites||[]){const a=rows.find(x=>x.sessionId===id);if(!a||a.slot>=slot)return false;}return true;}
function greedySchedule(d){const t=Date.now(),bad=validateInput(d);if(bad.length)return{schedule:[],elapsedMs:Date.now()-t,nodes:0,validationErrors:bad};const rows=[];let nodes=0;for(const s of d.sessions){const c=[];for(const slot of d.slots)for(const room of candidateRooms(d,s)){nodes++;if(canPlace(d,s,slot,room,rows))c.push({sessionId:s.id,slot,roomId:room.id,score:preferenceScore(s,slot,room)});}c.sort((a,b)=>b.score-a.score||a.slot-b.slot||a.roomId.localeCompare(b.roomId));if(!c.length)return{schedule:rows,elapsedMs:Date.now()-t,nodes,validationErrors:["Greedy dead-end at "+s.id]};rows.push({sessionId:c[0].sessionId,slot:c[0].slot,roomId:c[0].roomId});}return{schedule:rows,elapsedMs:Date.now()-t,nodes,validationErrors:[]};}
function mrvBacktrackingSchedule(d){const t=Date.now(),bad=validateInput(d);if(bad.length)return{schedule:[],elapsedMs:Date.now()-t,nodes:0,validationErrors:bad};const rows=[],remaining=new Set(d.sessions.map(s=>s.id));let nodes=0;function domain(s){const out=[];for(const slot of d.slots)for(const room of candidateRooms(d,s)){nodes++;if(canPlace(d,s,slot,room,rows))out.push({sessionId:s.id,slot,roomId:room.id,score:preferenceScore(s,slot,room)});}return out.sort((a,b)=>b.score-a.score||a.slot-b.slot||a.roomId.localeCompare(b.roomId));}function search(){
 if(!remaining.size)return true;
 let chosen=null,dom=null;
 for(const id of remaining){
  const s=d.sessions.find(x=>x.id===id);
  if((s.prerequisites||[]).some(p=>remaining.has(p)))continue;
  const x=domain(s);
  if(!dom||x.length<dom.length||(x.length===dom.length&&s.id<chosen.id)){chosen=s;dom=x;}
  if(!x.length)return false;
 }
 if(!chosen)return false;
 for(const c of dom){
  nodes++;rows.push({sessionId:c.sessionId,slot:c.slot,roomId:c.roomId});remaining.delete(chosen.id);
  let viable=true;
  for(const id of remaining){
   const s=d.sessions.find(x=>x.id===id);
   if((s.prerequisites||[]).some(p=>remaining.has(p)))continue;
   if(!domain(s).length){viable=false;break;}
  }
  if(viable&&search())return true;
  remaining.add(chosen.id);rows.pop();
 }
 return false;
}const ok=search();return{schedule:ok?rows.slice():[],elapsedMs:Date.now()-t,nodes,validationErrors:ok?[]:["Backtracking search found no feasible schedule."]};}
module.exports={makeDataset,validateInput,preferenceScore,validateSchedule,greedySchedule,mrvBacktrackingSchedule};
