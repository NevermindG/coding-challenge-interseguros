export function jwtMiddleware(req,res,next){
  const secret = process.env.JWT_SECRET;
  if(!secret) return next();
  const h = req.headers['authorization'] || '';
  if(!h.startsWith('Bearer ')) return res.status(401).json({error:'unauthorized'});
  const token = h.slice(7);
  if(token.length<10) return res.status(401).json({error:'bad token'});
  return next();
}
