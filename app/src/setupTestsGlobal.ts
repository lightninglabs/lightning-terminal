export default () => {
  process.env.TZ = 'UTC';
  // The app is served from the root path in tests.
  process.env.PUBLIC_URL = '';
};
