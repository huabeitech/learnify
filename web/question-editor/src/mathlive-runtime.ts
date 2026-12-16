// MathLive registers <math-field> when its browser entry is loaded.
import "mathlive"
import type { MathfieldElement as Mathfield } from "mathlive"
import "mathlive/fonts.css"

export function createMathfield() {
  const MathfieldElement = customElements.get("math-field") as
    | typeof Mathfield
    | undefined
  if (!MathfieldElement) throw new Error("MathLive 未注册 math-field")

  // Load bundled font assets through the host bundler, including under a subpath.
  MathfieldElement.fontsDirectory = null
  MathfieldElement.soundsDirectory = null
  return new MathfieldElement()
}
