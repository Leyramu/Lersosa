import { createModuleDeploymentManifest, type RemotePackageJson } from '@lersosa/tooling-workspace/microfrontends/remoteManifest';
import { stellarRemoteManifest } from './remote';

export function createStellarDeploymentManifest(packageJson: RemotePackageJson) {
  return createModuleDeploymentManifest({
    kind: 'admin',
    name: 'stellar',
    packageName: packageJson.name,
    metadata: packageJson.lersosa?.remote,
    version: packageJson.version,
    entry: '/remotes/stellar/remote.js',
    sourceManifest: stellarRemoteManifest,
    ownerTeam: 'admin-platform',
    codeowners: ['@lersosa/admin-platform']
  });
}
