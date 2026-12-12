import { resolve } from 'node:path';
import { writeRemoteDeploymentManifest } from '@lersosa/tooling-workspace/microfrontends/remoteManifest';
await writeRemoteDeploymentManifest(resolve(import.meta.dirname, '..'), resolve(import.meta.dirname, '../../../..'));
