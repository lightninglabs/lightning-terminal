// jest-dom adds custom jest matchers for asserting on DOM nodes.
// allows you to do things like:
// expect(element).toHaveTextContent(/react/i)
// learn more: https://github.com/testing-library/jest-dom
import '@testing-library/jest-dom/vitest';
// enable i18n translations in unit tests
import './i18n';
// adds support for lottie-web animations in unit test env
import 'vitest-canvas-mock';

// mock localStorage & sessionStorage in unit tests
vi.spyOn(window.localStorage.__proto__, 'setItem');
vi.spyOn(window.localStorage.__proto__, 'getItem');
vi.spyOn(window.sessionStorage.__proto__, 'setItem');
vi.spyOn(window.sessionStorage.__proto__, 'getItem');

// Use the mocks in the __mocks__ dir for these packages in every test.
vi.mock('debug', () => import('./__mocks__/debug'));
vi.mock('file-saver', () => import('./__mocks__/file-saver'));
vi.mock('@improbable-eng/grpc-web', () => import('./__mocks__/@improbable-eng/grpc-web'));

beforeEach(() => {
  vi.clearAllMocks();
});

// jsdom does not implement the SVG `transform` property, which d3 reads when
// it animates a chart.
Object.defineProperty(SVGElement.prototype, 'transform', {
  get: () => ({ baseVal: { consolidate: () => null } }),
});
