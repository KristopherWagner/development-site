import type { Config } from 'jest';

const config: Config = {
  clearMocks: true,
  collectCoverage: true,
  coverageDirectory: 'coverage',
  collectCoverageFrom: ['<rootDir>/src/**/*.(js|ts|tsx)'],
  coveragePathIgnorePatterns: [
    '\\.d\\.ts',
    'routeTree.gen.ts',
    '__root.tsx',
    '<rootDir>/src/index.tsx',
    '<rootDir>/src/routes/',
    '<rootDir>/src/dev-api.ts',
  ],
  coverageProvider: 'v8',
  moduleFileExtensions: ['js', 'ts', 'tsx'],
  setupFiles: ['./setupTests.tsx'],
  testEnvironment: 'jsdom',
  testMatch: ['**/?(*.)+(spec|test).[tj]s?(x)'],
  testPathIgnorePatterns: ['/node_modules/'],
  transform: {
    '^.+\\.(t|j)sx?$': [
      '@swc/jest',
      {
        jsc: {
          parser: {
            tsx: true,
            syntax: 'typescript',
          },
          transform: {
            react: {
              runtime: 'automatic',
            },
            optimizer: {
              globals: {
                vars: {
                  'import.meta.env.DEV': 'true',
                  'import.meta.env.PUBLIC_LFC_API_BASE_URL': '""',
                },
              },
            },
          },
        },
        module: {
          type: 'commonjs',
        },
      },
    ],
  },
  moduleNameMapper: {
    '\\.(jpg|jpeg|png|gif|eot|otf|webp|svg|ttf|woff|woff2|mp4|webm|wav|mp3|m4a|aac|oga)$':
      '<rootDir>/src/__mocks__/fileMock.js',
    '\\.(css|less|scss|sass)$': '<rootDir>/src/__mocks__/styleMock.js',
  },
};

export default config;
