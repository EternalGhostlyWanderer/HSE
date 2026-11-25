import { rmSync } from 'node:fs';

rmSync(new URL('../api/data/db.json', import.meta.url), { force: true });
console.log('Данные сброшены: при следующем запуске API создаст db.json из api/src/seed.json');
