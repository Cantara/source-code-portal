// 3D models in the diagram frame: a ```stl block (ASCII STL, as text holds it) drawn with three.js in the page's primary colour,
// turned with a pointer or a finger (orbit controls), saved as a PNG of the view.
import {
  AmbientLight,
  Color,
  DirectionalLight,
  Mesh,
  MeshStandardMaterial,
  PerspectiveCamera,
  Scene as View,
  WebGLRenderer,
} from "three"
import { OrbitControls } from "three/addons/controls/OrbitControls.js"
import { STLLoader } from "three/addons/loaders/STLLoader.js"
import type { Colours } from "./colours"
import type { Scene } from "./renderer"

export async function scene(host: HTMLElement, source: string, c: Colours): Promise<Scene> {
  if (!/^\s*solid\b/i.test(source)) throw new Error("only ASCII STL, which starts with solid, is drawn from a code block")
  const geometry = new STLLoader().parse(source)
  const count = geometry.getAttribute("position")?.count ?? 0
  if (count === 0) {
    geometry.dispose()
    throw new Error("the model has no triangles")
  }
  geometry.center()
  geometry.computeBoundingSphere()
  const r = geometry.boundingSphere?.radius || 1
  let renderer: WebGLRenderer
  try {
    renderer = new WebGLRenderer({ antialias: true, alpha: true, preserveDrawingBuffer: true })
  } catch {
    geometry.dispose()
    throw new Error("this browser cannot draw in 3D (WebGL is off)")
  }
  renderer.setPixelRatio(Math.min(devicePixelRatio, 2))
  const view = new View()
  const material = new MeshStandardMaterial({ color: new Color(c.primary), roughness: 0.55, metalness: 0.1, flatShading: true })
  view.add(new Mesh(geometry, material))
  const ambient = new AmbientLight(0xffffff, c.dark ? 1.1 : 0.8)
  view.add(ambient)
  const key = new DirectionalLight(0xffffff, 2)
  key.position.set(1, 2, 3)
  const back = new DirectionalLight(0xffffff, 0.7)
  back.position.set(-2, -1, -2)
  view.add(key, back)
  const camera = new PerspectiveCamera(40, 16 / 9, r / 100, r * 100)
  camera.position.set(r * 1.6, r * 1.1, r * 2.2)
  const controls = new OrbitControls(camera, renderer.domElement)
  const draw = () => renderer.render(view, camera)
  controls.addEventListener("change", draw)
  const triangles = Math.round(count / 3)
  const title = `${triangles.toLocaleString("en")} ${triangles === 1 ? "triangle" : "triangles"}`
  renderer.domElement.setAttribute("role", "img")
  renderer.domElement.setAttribute("aria-label", `3D model, ${title}; drag to turn it, the wheel or a pinch zooms`)
  host.append(renderer.domElement)
  return {
    title,
    resize(width, height) {
      renderer.setSize(width, height)
      camera.aspect = width / height
      // a view taller than wide (a phone, expanded) widens the vertical angle, so the model still fits from side to side
      camera.fov = camera.aspect >= 1 ? 40 : (2 * Math.atan(Math.tan((20 * Math.PI) / 180) / camera.aspect) * 180) / Math.PI
      camera.updateProjectionMatrix()
      draw()
    },
    recolour(next) {
      material.color.set(next.primary)
      ambient.intensity = next.dark ? 1.1 : 0.8
      draw()
    },
    async png() {
      draw()
      const blob = await new Promise<Blob | null>((ok) => renderer.domElement.toBlob(ok, "image/png"))
      if (!blob) throw new Error("no PNG")
      return blob.arrayBuffer()
    },
    dispose() {
      controls.dispose()
      geometry.dispose()
      material.dispose()
      renderer.dispose()
      // a browser keeps only some 16 live WebGL contexts: this one is given back now, not when it is collected
      renderer.forceContextLoss()
      renderer.domElement.remove()
    },
  }
}
