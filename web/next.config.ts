import type { NextConfig } from "next"

const apiOrigin = process.env.LEARNIFY_API_ORIGIN ?? "http://127.0.0.1:8080"

const nextConfig: NextConfig = {
  experimental: { proxyClientMaxBodySize: 52 * 1024 * 1024 },
  async redirects() {
    return [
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
  async rewrites() {
    return [
      {
        source: "/api/v1/:path*",
        destination: new URL("/api/v1/:path*", apiOrigin).href,
      },
    ]
  },
}

export default nextConfig
