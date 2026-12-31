import "@testing-library/jest-dom/vitest";

// jsdom does not implement scrollIntoView; the navigator reveals the current
// row with it, so every test that mounts the navigator needs a no-op.
if (typeof Element.prototype.scrollIntoView !== "function") {
  Element.prototype.scrollIntoView = () => undefined;
}

// jsdom's setPointerCapture accepts only its own simulated mouse (pointer id 1)
// and throws for the pointers fireEvent dispatches. It tracks no capture either
// way, so tests that drag need a no-op.
Element.prototype.setPointerCapture = () => undefined;
