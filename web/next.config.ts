import type { NextConfig } from "next"

const nextConfig: NextConfig = {
  devIndicators: false,
  turbopack: {
    root: __dirname,
  },
  output: process.env.LEARNIFY_STANDALONE === "1" ? "standalone" : undefined,
  experimental: {
    proxyClientMaxBodySize: 52 * 1024 * 1024,
    // Keep React debug data in the RSC response so hydration survives HMR disconnects.
    reactDebugChannel: false,
  },
  async redirects() {
    return [
      { source: "/", destination: "/learn", permanent: false },
      ...["courses", "practice", "exams", "user"].map((section) => ({
        source: `/${section}/:path*`,
        destination: `/learn/${section}/:path*`,
        permanent: false,
      })),
      ...["/console/exams", "/console/question-bank", "/dashboard/exams"].map(
        (source) => ({
          source,
          destination: "/dashboard/exams/questions",
          permanent: false,
        })
      ),
      ...["/console/exams", "/console/question-bank"].flatMap((prefix) =>
        ["questions", "knowledge-points", "papers", "papers/:id/edit"].map(
          (suffix) => ({
            source: `${prefix}/${suffix}`,
            destination: `/dashboard/exams/${suffix}`,
            permanent: false,
          })
        )
      ),
      {
        source: "/console/practices",
        destination: "/dashboard/practices",
        permanent: false,
      },
    ]
  },
}

export default nextConfig
