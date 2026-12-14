const path = require('path');

/**
 * A Jest transform for the static assets that the app imports, which Jest
 * cannot parse. An SVG becomes a component that renders its file name, so that
 * a test can find an icon by the name of its file. Every other asset becomes
 * its file name.
 */
module.exports = {
  process(src, filename) {
    const name = JSON.stringify(path.basename(filename));
    if (!filename.endsWith('.svg')) {
      return `module.exports = ${name};`;
    }

    return `const React = require('react');
module.exports = {
  __esModule: true,
  default: ${name},
  ReactComponent: React.forwardRef((props, ref) =>
    React.createElement('svg', { ...props, ref }, ${name}),
  ),
};`;
  },
};
