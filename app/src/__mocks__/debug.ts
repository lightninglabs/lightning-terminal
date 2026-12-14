// export this mock function so the executions can be checked in tests
export const debugMock = vi.fn();

const debug = vi.fn(() => {
  // return the exported mock above each time `debug()` is called
  return debugMock;
});

export default debug;
