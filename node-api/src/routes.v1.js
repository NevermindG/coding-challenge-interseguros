import { Router } from 'express';
import { computeStats } from './domain/stats.js';
import { jwtMiddleware } from './auth/middleware.js';

const router = Router();
router.get('/health', (_req,res)=>res.json({status:'ok'}));
router.post('/estadisticas', jwtMiddleware, (req,res)=>{
  const {Q,R}=req.body||{};
  if(!Array.isArray(Q) || !Array.isArray(R)) return res.status(400).json({error:'Q y R requeridos'});
  try{ return res.json(computeStats(Q,R)); }catch(e){ return res.status(400).json({error:e.message}); }
});
export default router;
