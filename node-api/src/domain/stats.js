function isRectangular(m){
  if(!Array.isArray(m) || m.length===0) return false;
  const c = (m[0]||[]).length; if(!c) return false;
  return m.every(r => Array.isArray(r) && r.length===c && r.every(Number.isFinite));
}
function isDiagonal(m){
  if(!isRectangular(m)) return false;
  const r=m.length,c=m[0].length;
  for(let i=0;i<r;i++){ for(let j=0;j<c;j++){ if(i!==j && Math.abs(m[i][j])>1e-12) return false; } }
  return true;
}
export function computeStats(Q,R){
  if(!isRectangular(Q)||!isRectangular(R)) throw new Error('Q y R deben ser rectangulares');
  let max=-Infinity,min=Infinity,sum=0,count=0;
  const eat=m=>m.forEach(row=>row.forEach(v=>{ if(v>max)max=v; if(v<min)min=v; sum+=v; count++; }));
  eat(Q); eat(R);
  const average = count ? sum / count : 0;
  return { max, min, sum, count, average, diagonal:{ Q:isDiagonal(Q), R:isDiagonal(R) }, shape:{ Q:[Q.length,Q[0].length], R:[R.length,R[0].length] } };
}
