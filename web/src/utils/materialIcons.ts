const iconModules = import.meta.glob<string>('../../node_modules/material-icon-theme/icons/*.svg', {
  eager: true,
  import: 'default',
})

function resolveIconUrl(iconName: string): string {
  const key = Object.keys(iconModules).find((k) => k.endsWith(`/${iconName}.svg`))
  if (key && iconModules[key]) {
    return iconModules[key]
  }
  const fallbackKey = Object.keys(iconModules).find((k) => k.endsWith('/file.svg'))
  return fallbackKey ? (iconModules[fallbackKey] ?? '') : ''
}

const FILE_NAME_ICONS: Record<string, string> = {
  'go.mod': 'go-mod',
  'go.sum': 'go-mod',
  'go.work': 'go-mod',
  dockerfile: 'docker',
  'docker-compose.yml': 'docker',
  'docker-compose.yaml': 'docker',
  makefile: 'makefile',
  '.gitignore': 'git',
  '.gitattributes': 'git',
  '.gitmodules': 'git',
  '.env': 'tune',
  '.env.local': 'tune',
  '.env.example': 'tune',
  'package.json': 'nodejs',
  'package-lock.json': 'nodejs',
  'tsconfig.json': 'tsconfig',
  'vite.config.ts': 'vite',
  'vite.config.js': 'vite',
  'readme.md': 'readme',
  license: 'certificate',
  'license.md': 'certificate',
}

const EXTENSION_ICONS: Record<string, string> = {
  go: 'go',
  ts: 'typescript',
  mts: 'typescript',
  cts: 'typescript',
  tsx: 'react_ts',
  js: 'javascript',
  mjs: 'javascript',
  cjs: 'javascript',
  jsx: 'react',
  vue: 'vue',
  py: 'python',
  rs: 'rust',
  java: 'java',
  kt: 'kotlin',
  swift: 'swift',
  rb: 'ruby',
  php: 'php',
  c: 'c',
  h: 'h',
  cpp: 'cpp',
  hpp: 'hpp',
  cs: 'csharp',
  html: 'html',
  htm: 'html',
  css: 'css',
  scss: 'sass',
  sass: 'sass',
  less: 'less',
  json: 'json',
  jsonc: 'json',
  yaml: 'yaml',
  yml: 'yaml',
  toml: 'toml',
  xml: 'xml',
  md: 'markdown',
  markdown: 'markdown',
  mdx: 'mdx',
  sql: 'database',
  db: 'database',
  sqlite: 'database',
  sh: 'console',
  bash: 'console',
  zsh: 'console',
  ps1: 'powershell',
  svg: 'svg',
  png: 'image',
  jpg: 'image',
  jpeg: 'image',
  gif: 'image',
  webp: 'image',
  ico: 'image',
  pdf: 'pdf',
  zip: 'zip',
  tar: 'zip',
  gz: 'zip',
  lock: 'lock',
  txt: 'document',
  log: 'log',
  csv: 'table',
  proto: 'proto',
  graphql: 'graphql',
  gql: 'graphql',
}

const FOLDER_ICONS: Record<string, string> = {
  src: 'folder-src',
  components: 'folder-components',
  views: 'folder-views',
  pages: 'folder-views',
  stores: 'folder-store',
  store: 'folder-store',
  services: 'folder-api',
  api: 'folder-api',
  server: 'folder-server',
  backend: 'folder-server',
  utils: 'folder-utils',
  helpers: 'folder-helper',
  config: 'folder-config',
  router: 'folder-routes',
  routers: 'folder-routes',
  routes: 'folder-routes',
  assets: 'folder-resource',
  public: 'folder-public',
  images: 'folder-images',
  img: 'folder-images',
  styles: 'folder-css',
  css: 'folder-css',
  tests: 'folder-test',
  test: 'folder-test',
  __tests__: 'folder-test',
  docs: 'folder-docs',
  doc: 'folder-docs',
  scripts: 'folder-scripts',
  storage: 'folder-database',
  database: 'folder-database',
  db: 'folder-database',
  node_modules: 'folder-node',
  '.git': 'folder-git',
  '.github': 'folder-github',
  '.vscode': 'folder-vscode',
  dist: 'folder-dist',
  build: 'folder-dist',
  bin: 'folder-dist',
}

export function getMaterialFileIconUrl(fileName: string): string {
  const lower = fileName.toLowerCase()
  const exact = FILE_NAME_ICONS[lower]
  if (exact) {
    return resolveIconUrl(exact)
  }
  const dot = lower.lastIndexOf('.')
  if (dot > 0 && dot < lower.length - 1) {
    const ext = lower.slice(dot + 1)
    const mapped = EXTENSION_ICONS[ext]
    if (mapped) {
      return resolveIconUrl(mapped)
    }
  }
  return resolveIconUrl('file')
}

export function getMaterialFolderIconUrl(folderName: string, open: boolean): string {
  const lower = folderName.toLowerCase()
  const base = FOLDER_ICONS[lower] ?? 'folder'
  const candidate = open ? `${base}-open` : base
  const url = resolveIconUrl(candidate)
  if (url) return url
  return resolveIconUrl(open ? 'folder-open' : 'folder')
}
