export type WebThemeOptions = {
  skinName: string;
  sideTheme: 'theme-dark' | 'theme-light';
  dark: boolean;
  primaryColor?: string;
};

export function applyWebTheme(options: WebThemeOptions): void {
  const root = document.documentElement;
  root.dataset.skin = options.skinName;
  root.dataset.sideTheme = options.sideTheme;
  root.classList.toggle('dark', options.dark);
  if (options.primaryColor) root.style.setProperty('--color-primary', options.primaryColor);
  else root.style.removeProperty('--color-primary');
}

export function clearWebTheme(): void {
  const root = document.documentElement;
  delete root.dataset.skin;
  delete root.dataset.sideTheme;
  root.classList.remove('dark');
  root.style.removeProperty('--color-primary');
}
