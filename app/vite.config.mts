import react from '@vitejs/plugin-react';
import { defineConfig, loadEnv } from 'vite';
import svgr from 'vite-plugin-svgr';

/** The gRPC services that the dev server forwards to a locally running litd. */
const GRPC_SERVICES = [
  '/lnrpc.Lightning',
  '/looprpc.SwapClient',
  '/poolrpc.Trader',
  '/frdrpc.FaradayServer',
  '/litrpc.Session',
  '/litrpc.Accounts',
  '/litrpc.Status',
];

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), ['REACT_APP_', 'PUBLIC_URL']);
  // The path that the app is served under, without a trailing slash. It is
  // empty when the app is served from the root path.
  const publicUrl = env.PUBLIC_URL || '';

  return {
    base: `${publicUrl}/`,
    plugins: [
      react(),
      // Every SVG import provides a `ReactComponent` export. An import that
      // needs the URL of the file instead adds the `?url` suffix.
      svgr({
        include: '**/*.svg',
        svgrOptions: { exportType: 'named', ref: true, titleProp: true },
      }),
    ],
    resolve: {
      // Resolve imports such as `components/base` from the `baseUrl` set in
      // tsconfig.json.
      tsconfigPaths: true,
      alias: [
        // The ES module build of react-virtualized imports a name that does
        // not exist, which fails the build. Its CommonJS build does not.
        { find: /^react-virtualized$/, replacement: 'react-virtualized/dist/commonjs' },
      ],
    },
    css: {
      preprocessorOptions: {
        scss: {
          // Bootstrap 4 is written with Sass features that Dart Sass has
          // deprecated, which prints hundreds of warnings on every build.
          silenceDeprecations: [
            'import',
            'global-builtin',
            'color-functions',
            'if-function',
            'abs-percent',
          ],
        },
      },
    },
    // The app reads its settings from `process.env`, which does not exist in
    // the browser, so each value is replaced at build time.
    define: {
      'process.env.PUBLIC_URL': JSON.stringify(publicUrl),
      'process.env.REACT_APP_DEV_HOST': JSON.stringify(env.REACT_APP_DEV_HOST || ''),
      'process.env.REACT_APP_USE_SAMPLE_DATA': JSON.stringify(
        env.REACT_APP_USE_SAMPLE_DATA || '',
      ),
    },
    server: {
      port: 3000,
      proxy: Object.fromEntries(
        GRPC_SERVICES.map(path => [
          path,
          { target: 'https://localhost:8443', ws: true, secure: false },
        ]),
      ),
    },
    build: {
      outDir: 'build',
      // litd tells the browser to cache the files under this dir for a year,
      // which is safe because their names contain a hash of their content.
      assetsDir: 'static',
      // Emit every asset as a file. A small SVG would otherwise be inlined as a
      // data URL that contains quotes, which is not valid in the unquoted CSS
      // `url()` that the styles put it in.
      assetsInlineLimit: 0,
      // Ship the source maps so that an error in the browser console points to
      // the original source.
      sourcemap: true,
    },
  };
});
