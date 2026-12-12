import { mkdirSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { createCipheriv, randomBytes, pbkdf2Sync } from 'node:crypto';

export type ProtectionEnvironment = Record<string, string>;
export type EnvironmentLoader = (mode: string, cwd: string, prefix?: string) => ProtectionEnvironment;

function parseEnvFile(filePath: string): ProtectionEnvironment {
  if (!statSync(filePath, { throwIfNoEntry: false })?.isFile()) return {};

  const env: ProtectionEnvironment = {};
  for (const line of readFileSync(filePath, 'utf8').split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith('#')) continue;

    const separator = trimmed.indexOf('=');
    if (separator <= 0) continue;

    const key = trimmed.slice(0, separator).trim();
    const rawValue = trimmed.slice(separator + 1).trim();
    env[key] = rawValue.replace(/^(['"])(.*)\1$/, '$2');
  }
  return env;
}

export function loadEnvFiles(mode: string, cwd: string, prefix = ''): ProtectionEnvironment {
  const files = ['.env', '.env.local', `.env.${mode}`, `.env.${mode}.local`];
  const loaded: ProtectionEnvironment = Object.assign({}, ...files.map((file) => parseEnvFile(path.join(cwd, file))));
  for (const [key, value] of Object.entries(process.env)) {
    if (typeof value === 'string') loaded[key] = value;
  }

  const filtered: ProtectionEnvironment = {};
  for (const [key, value] of Object.entries(loaded)) {
    if (key.startsWith(prefix)) filtered[key] = value;
  }
  return filtered;
}

export function loadProtectionEnv(mode: string, cwd: string, loader: EnvironmentLoader = loadEnvFiles): ProtectionEnvironment {
  return loader(mode, cwd, '');
}

function collectFiles(directory: string): string[] {
  return readdirSync(directory).flatMap((entry) => {
    const file = path.join(directory, entry);
    return statSync(file).isDirectory() ? collectFiles(file) : [file];
  });
}

export function protectModelTree(inputDirectory: string, outputDirectory: string, encrypt: (data: Buffer) => Buffer): number {
  const inputRoot = path.resolve(inputDirectory);
  const outputRoot = path.resolve(outputDirectory);
  if (inputRoot === outputRoot) throw new Error('Input and output directories must be different');

  let count = 0;
  for (const sourceFile of collectFiles(inputRoot)) {
    const relative = path.relative(inputRoot, sourceFile);
    const outputFile = path.join(outputRoot, `${relative}.enc`);
    mkdirSync(path.dirname(outputFile), { recursive: true });
    writeFileSync(outputFile, encrypt(readFileSync(sourceFile)));
    count += 1;
  }
  return count;
}

export function createModelEncryptor(env: ProtectionEnvironment): (data: Buffer) => Buffer {
  const passphrase = env.VITE_LIVE2D_PASSPHRASE;
  const saltHex = env.VITE_LIVE2D_SALT;
  if (!passphrase) throw new Error('VITE_LIVE2D_PASSPHRASE is required');
  if (!saltHex) throw new Error('VITE_LIVE2D_SALT is required');
  const iterations = Number.parseInt(env.VITE_LIVE2D_PBKDF2_ITERATIONS || '100000', 10);
  const key = pbkdf2Sync(passphrase, Buffer.from(saltHex, 'hex'), iterations, 32, 'sha256');

  return (data) => {
    const iv = randomBytes(12);
    const cipher = createCipheriv('aes-256-gcm', key, iv);
    const encrypted = Buffer.concat([cipher.update(data), cipher.final()]);
    const header = Buffer.alloc(20);
    header.write('L2DE', 0, 'ascii');
    header.writeUInt32LE(1, 4);
    iv.copy(header, 8);
    return Buffer.concat([header, encrypted, cipher.getAuthTag()]);
  };
}

function argument(name: string, fallback: string): string {
  const index = process.argv.indexOf(name);
  return index >= 0 && process.argv[index + 1] ? process.argv[index + 1] : fallback;
}

if (import.meta.main) {
  const cwd = process.cwd();
  const mode = argument('--mode', 'production');
  const input = argument('--input', path.join(cwd, 'model-source', 'YaDianNa'));
  const output = argument('--output', path.join(cwd, 'public', 'models', 'YaDianNa'));
  const env = loadProtectionEnv(mode, cwd);
  const count = protectModelTree(input, output, createModelEncryptor(env));
  console.log(`Protected ${count} model assets from ${input} to ${output}`);
}
