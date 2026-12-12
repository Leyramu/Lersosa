import { createModuleDeploymentManifest, type RemotePackageJson } from '@lersosa/tooling-workspace/microfrontends/remoteManifest';
import { ossRemoteManifest } from './remote';

export function createOssDeploymentManifest(packageJson: RemotePackageJson) {
  return createModuleDeploymentManifest({
    kind: 'admin',
    name: 'oss',
    packageName: packageJson.name,
    metadata: packageJson.lersosa?.remote,
    version: packageJson.version,
    entry: '/remotes/oss/remote.js',
    sourceManifest: ossRemoteManifest,
    ownerTeam: 'admin-platform',
    codeowners: ['@lersosa/admin-platform']
  });
}
