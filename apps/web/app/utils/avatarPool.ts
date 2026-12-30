// The avatar fallback pool for this site.
//
// Why this file exists: KunUI's `avatarFallbackPool` defaults to `[]`, and an
// empty pool makes `pickAvatarFallback` return the single bundled
// `KUN_AVATAR_FALLBACK` data URI for every seed. Nothing throws and nothing
// 404s -- every account without an avatar image simply renders the SAME
// picture. 94.3% of NextMoe accounts have no avatar, so that is most of the
// faces here: measured on the live forum before this file existed, one page
// carried 68 avatar <img> elements belonging to 47 distinct users and rendered
// 1 distinct image.
//
// The pick is `hash(user.name) % pool.length`, so this array is an INDEX
// SPACE, not a ranking: replacing an entry in place moves only the users who
// land on it, while changing the array's LENGTH re-assigns everybody. Keep the
// baked fallback below the same length as the live pool.
//
// See @kungal/ui-vue `docs/INTEGRATION.md` 7.1.
interface KunAvatarPoolResponse {
  code: number
  data: { version: string; variant: string; urls: string[] } | null
}

// Baked snapshot of pool version `a0ace14cc4d6d06e`, so a failed or offline fetch
// degrades to a STALE pool rather than back to one repeated image. Safe to bake
// only because these URLs are content-addressed (`<sha256>_128.webp`): unlike
// the positional `/stickers/{pack}/{n}.webp` path this API replaced, a snapshot
// of them cannot rot.
//
// To refresh (rarely needed -- only to show newer pictures):
//
//   curl -s https://sticker.kungal.com/api/v1/avatar-pool | jq -r '.data.urls[]'
export const AVATAR_POOL_FALLBACK: string[] = [
  'https://image.kungal.iloveren.link/f8/86/f886f9995dc6943d6b719a9f58374248ca8920da3968c4b758ab8c38b073b95f_128.webp',
  'https://image.kungal.iloveren.link/16/b3/16b3ca787888e88a33551b01bfa7bc2956328080253392ce341742a3cedfe931_128.webp',
  'https://image.kungal.iloveren.link/45/9f/459fefd3e37493b247a224a43112ce3d002d79ed597d88d059f6d3966f444770_128.webp',
  'https://image.kungal.iloveren.link/c6/5e/c65e98103613f27df9ed9570a3a441012f91da13bafba1456a90dd263fc31be1_128.webp',
  'https://image.kungal.iloveren.link/92/cb/92cb1e5144f1f4abe185a021b5282b2a0a1aac6a8594f75d88d8f70f5eb2ccec_128.webp',
  'https://image.kungal.iloveren.link/78/50/7850e9a52261c15afe7a79c8477cd935e3dc1a609ad2a768234f94f353c662c7_128.webp',
  'https://image.kungal.iloveren.link/8a/61/8a61877796e1b9a61ed25f753e696d83626f1e475055ef39f010966b81f77c62_128.webp',
  'https://image.kungal.iloveren.link/49/b9/49b98b9afc750b4fef4d3f86fadba597a585598941f7ff82d7cfe10ef93a173d_128.webp',
  'https://image.kungal.iloveren.link/3d/48/3d48edc188d29cd70b0bb77e94135828982f13c2306abdff8ccf15168eea36d0_128.webp',
  'https://image.kungal.iloveren.link/0d/7b/0d7bc5a6562f74465473a7ddd48d64f985ba0bd50bd08c0ab04d5826a15a5b41_128.webp',
  'https://image.kungal.iloveren.link/96/19/9619666260a0c167d69a4109614cb3e0fd101590abcba10e89845fa939e7530f_128.webp',
  'https://image.kungal.iloveren.link/d1/70/d170d3ed7c070d845d2623cb619fa99d987c774a38ed4ad3f9bb73f9e06699fd_128.webp',
  'https://image.kungal.iloveren.link/40/13/40137706017e1f0e4a4b761f84fd49bfb2951bb3653ab50f25c5f108358f9198_128.webp',
  'https://image.kungal.iloveren.link/99/37/9937e6ef41de5aa60db09ae9da8220bb2c636ada0998c57605e9907ced990942_128.webp',
  'https://image.kungal.iloveren.link/cf/63/cf631b57e2050a562b5fd5a12f1d9e06d4614b5cf8a2a2248e057696fa62794b_128.webp',
  'https://image.kungal.iloveren.link/57/ae/57ae4326f85e518c0803ea9d31428593e6762603821040b278d48076a9041769_128.webp',
  'https://image.kungal.iloveren.link/e8/55/e85594b7d4fb76b256cf88d0164746bbe726753fa2ed2f303070cb047c270891_128.webp',
  'https://image.kungal.iloveren.link/6a/99/6a99e99bacb5e0b25162463a0f7de409157bc1458ce08f94ab755ab018e78dd0_128.webp',
  'https://image.kungal.iloveren.link/97/4b/974b8e62a295487559f36348fe2925518a48b9c768ca8202a4bad2ab9300d9fe_128.webp',
  'https://image.kungal.iloveren.link/f2/f8/f2f89c1713083381ad1ff3908862bbca7ef991edaf03b03ee5c35d5074c466be_128.webp',
  'https://image.kungal.iloveren.link/10/fa/10fa41e3402bb43b677b36316690085ae8e44099255f9b483b15abcde1f10273_128.webp',
  'https://image.kungal.iloveren.link/f0/5f/f05f5f2cde79232368191c8e82a1df0aad0ed6b7dcfe7b22599a06f8ebaf3e64_128.webp',
  'https://image.kungal.iloveren.link/a2/f8/a2f8eb7ba1412a2d3640c8cd9dc79f2b231cb9ef6eb5f4755801411ae737c9d9_128.webp',
  'https://image.kungal.iloveren.link/74/2d/742d29a942f3de4a5653f02208bc005a0b2341eee51055895f21c12f3ebf4a12_128.webp',
  'https://image.kungal.iloveren.link/c9/f9/c9f9b9ebb5a4e6440b5a9d79a1097212db5ad50eb45f28fbbd7e090d21064864_128.webp',
  'https://image.kungal.iloveren.link/af/c9/afc9cd58d558e35d23e655631482bafc6cd79bf689a3af0f1b68ab04ea04aac9_128.webp',
  'https://image.kungal.iloveren.link/0d/2e/0d2ebb1d1a901e1a61e7918cd507ec6c3abcb4d28f0b62742f305923dff44b2d_128.webp',
  'https://image.kungal.iloveren.link/ed/2e/ed2e29406f96afdf7e797764839af20f7c8c2f987e0400cce6da23877905ed3a_128.webp',
  'https://image.kungal.iloveren.link/03/91/03912725b4b74e1175ee73c27ce3513d06bd6a0fde20827cc279f5e93a0c9232_128.webp',
  'https://image.kungal.iloveren.link/e9/e0/e9e0508bc73fafbebf26f45c396041ac21d9e452d91d5e952658df38b2ebf544_128.webp',
  'https://image.kungal.iloveren.link/23/a7/23a7bf6ade813b8c3ed267c0cea2fdd390e766d3df8f0ea121ab4d0eb3faf88a_128.webp',
  'https://image.kungal.iloveren.link/bf/f0/bff03d5a662b7adc78c399088605837f3c730a08ea3a8ef211628563da9979d3_128.webp',
  'https://image.kungal.iloveren.link/f8/86/f886f9995dc6943d6b719a9f58374248ca8920da3968c4b758ab8c38b073b95f_128.webp',
  'https://image.kungal.iloveren.link/16/b3/16b3ca787888e88a33551b01bfa7bc2956328080253392ce341742a3cedfe931_128.webp',
  'https://image.kungal.iloveren.link/45/9f/459fefd3e37493b247a224a43112ce3d002d79ed597d88d059f6d3966f444770_128.webp',
  'https://image.kungal.iloveren.link/c6/5e/c65e98103613f27df9ed9570a3a441012f91da13bafba1456a90dd263fc31be1_128.webp',
  'https://image.kungal.iloveren.link/92/cb/92cb1e5144f1f4abe185a021b5282b2a0a1aac6a8594f75d88d8f70f5eb2ccec_128.webp',
  'https://image.kungal.iloveren.link/78/50/7850e9a52261c15afe7a79c8477cd935e3dc1a609ad2a768234f94f353c662c7_128.webp',
  'https://image.kungal.iloveren.link/8a/61/8a61877796e1b9a61ed25f753e696d83626f1e475055ef39f010966b81f77c62_128.webp',
  'https://image.kungal.iloveren.link/49/b9/49b98b9afc750b4fef4d3f86fadba597a585598941f7ff82d7cfe10ef93a173d_128.webp',
  'https://image.kungal.iloveren.link/3d/48/3d48edc188d29cd70b0bb77e94135828982f13c2306abdff8ccf15168eea36d0_128.webp',
  'https://image.kungal.iloveren.link/0d/7b/0d7bc5a6562f74465473a7ddd48d64f985ba0bd50bd08c0ab04d5826a15a5b41_128.webp',
  'https://image.kungal.iloveren.link/96/19/9619666260a0c167d69a4109614cb3e0fd101590abcba10e89845fa939e7530f_128.webp',
  'https://image.kungal.iloveren.link/d1/70/d170d3ed7c070d845d2623cb619fa99d987c774a38ed4ad3f9bb73f9e06699fd_128.webp',
  'https://image.kungal.iloveren.link/40/13/40137706017e1f0e4a4b761f84fd49bfb2951bb3653ab50f25c5f108358f9198_128.webp',
  'https://image.kungal.iloveren.link/99/37/9937e6ef41de5aa60db09ae9da8220bb2c636ada0998c57605e9907ced990942_128.webp',
  'https://image.kungal.iloveren.link/cf/63/cf631b57e2050a562b5fd5a12f1d9e06d4614b5cf8a2a2248e057696fa62794b_128.webp',
  'https://image.kungal.iloveren.link/57/ae/57ae4326f85e518c0803ea9d31428593e6762603821040b278d48076a9041769_128.webp',
  'https://image.kungal.iloveren.link/e8/55/e85594b7d4fb76b256cf88d0164746bbe726753fa2ed2f303070cb047c270891_128.webp',
  'https://image.kungal.iloveren.link/6a/99/6a99e99bacb5e0b25162463a0f7de409157bc1458ce08f94ab755ab018e78dd0_128.webp',
  'https://image.kungal.iloveren.link/97/4b/974b8e62a295487559f36348fe2925518a48b9c768ca8202a4bad2ab9300d9fe_128.webp',
  'https://image.kungal.iloveren.link/f2/f8/f2f89c1713083381ad1ff3908862bbca7ef991edaf03b03ee5c35d5074c466be_128.webp',
  'https://image.kungal.iloveren.link/10/fa/10fa41e3402bb43b677b36316690085ae8e44099255f9b483b15abcde1f10273_128.webp',
  'https://image.kungal.iloveren.link/f0/5f/f05f5f2cde79232368191c8e82a1df0aad0ed6b7dcfe7b22599a06f8ebaf3e64_128.webp',
  'https://image.kungal.iloveren.link/a2/f8/a2f8eb7ba1412a2d3640c8cd9dc79f2b231cb9ef6eb5f4755801411ae737c9d9_128.webp',
  'https://image.kungal.iloveren.link/74/2d/742d29a942f3de4a5653f02208bc005a0b2341eee51055895f21c12f3ebf4a12_128.webp',
  'https://image.kungal.iloveren.link/c9/f9/c9f9b9ebb5a4e6440b5a9d79a1097212db5ad50eb45f28fbbd7e090d21064864_128.webp',
  'https://image.kungal.iloveren.link/af/c9/afc9cd58d558e35d23e655631482bafc6cd79bf689a3af0f1b68ab04ea04aac9_128.webp',
  'https://image.kungal.iloveren.link/0d/2e/0d2ebb1d1a901e1a61e7918cd507ec6c3abcb4d28f0b62742f305923dff44b2d_128.webp',
  'https://image.kungal.iloveren.link/ed/2e/ed2e29406f96afdf7e797764839af20f7c8c2f987e0400cce6da23877905ed3a_128.webp',
  'https://image.kungal.iloveren.link/03/91/03912725b4b74e1175ee73c27ce3513d06bd6a0fde20827cc279f5e93a0c9232_128.webp',
  'https://image.kungal.iloveren.link/e9/e0/e9e0508bc73fafbebf26f45c396041ac21d9e452d91d5e952658df38b2ebf544_128.webp',
  'https://image.kungal.iloveren.link/23/a7/23a7bf6ade813b8c3ed267c0cea2fdd390e766d3df8f0ea121ab4d0eb3faf88a_128.webp',
  'https://image.kungal.iloveren.link/bf/f0/bff03d5a662b7adc78c399088605837f3c730a08ea3a8ef211628563da9979d3_128.webp',
]

// One fetch per process, NOT per render. Module scope is safe here precisely
// because the list is immutable and not user-specific -- module-scoped state
// that IS user-visible is shared across SSR requests and leaks between users.
let poolPromise: Promise<string[]> | null = null

// This site IS the origin of the pool, so it reads its own API over the internal
// base URL rather than looping out through the public hostname and back.
export const fetchAvatarPool = (): Promise<string[]> =>
  (poolPromise ??= (async () => {
    try {
      const res = await $fetch<KunAvatarPoolResponse>(
        `${useRuntimeConfig().apiBaseUrl}/api/v1/avatar-pool`,
        { timeout: 5000, retry: 1 }
      )
      const urls = res?.data?.urls
      return Array.isArray(urls) && urls.length > 0 ? urls : AVATAR_POOL_FALLBACK
    } catch {
      // Never fail a render over the default avatar.
      return AVATAR_POOL_FALLBACK
    }
  })())
