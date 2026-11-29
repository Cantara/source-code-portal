import { moduleRoute } from "@/features/manifests/module-route"
import { page } from "@/lib/page"

const p = page(moduleRoute)
export default p.Page
export const generateMetadata = p.generateMetadata
