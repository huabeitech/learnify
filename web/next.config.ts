import type { NextConfig } from "next"

const nextConfig: NextConfig = {
  devIndicators: false,
  output: process.env.LEARNIFY_STANDALONE === "1" ? "standalone" : undefined,
  experimental: { proxyClientMaxBodySize: 52 * 1024 * 1024 },
  async redirects() {
    return [
      { source: "/", destination: "/login", permanent: false },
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
