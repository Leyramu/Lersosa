import fs from 'fs';
import path from 'path';

export function minifyJsonFile(filePath: string): void {
  const content = fs.readFileSync(filePath, 'utf-8');
  const minified = JSON.stringify(JSON.parse(content));
  fs.writeFileSync(filePath, minified, 'utf-8');
}

function collectJsonFiles(directory: string): string[] {
  if (!fs.existsSync(directory)) return [];

  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const filePath = path.join(directory, entry.name);
    if (entry.isDirectory()) return collectJsonFiles(filePath);
    return entry.isFile() && filePath.endsWith('.json') ? [filePath] : [];
  });
}

function toOutputPath(outputRoot: string, filePath: string): string {
  return path.relative(outputRoot, filePath).split(path.sep).join('/');
}

export function minifyPublicJsonFiles(outputRoot: string): string[] {
  const minifiedFiles = collectJsonFiles(outputRoot);
  for (const filePath of minifiedFiles) {
    minifyJsonFile(filePath);
  }
  return minifiedFiles.map((filePath) => toOutputPath(outputRoot, filePath));
}
