import express from 'express';
import routes from './routes.v1.js';
import { metricsRouter } from './observability/metrics.js';
import swaggerUi from 'swagger-ui-express';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const app = express();
app.use(express.json({ limit: '1mb' }));

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const rootDir = path.join(__dirname, '..');

app.get('/openapi.yaml', (req, res) => {
  res.type('application/yaml').sendFile(path.join(rootDir, 'openapi.yaml'));
});

app.use(
  '/docs',
  swaggerUi.serve,
  swaggerUi.setup(null, {
    explorer: true,
    swaggerUrl: '/openapi.yaml',            
    swaggerOptions: { url: '/openapi.yaml' }, 
  })
);

app.use('/metrics', metricsRouter);
app.use('/v1', routes);

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => console.log(`Node API escuchando en :${PORT}`));
