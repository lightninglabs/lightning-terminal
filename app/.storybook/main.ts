import type { StorybookConfig } from '@storybook/react-vite';

const config: StorybookConfig = {
  stories: [
    // display the Loop page as the first story int he list
    '../src/__stories__/LoopPage.stories.tsx',
    '../src/**/*.stories.@(ts|tsx|js|jsx|mdx)',
  ],

  addons: ['@storybook/addon-links', '@storybook/addon-docs'],

  framework: {
    name: '@storybook/react-vite',
    options: {},
  },

  staticDirs: ['../public'],
};

export default config;
