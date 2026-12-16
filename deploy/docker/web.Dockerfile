FROM node:24.21.0-bookworm-slim AS build
ENV NEXT_TELEMETRY_DISABLED=1 LEARNIFY_STANDALONE=1
WORKDIR /app
RUN npm install -g pnpm@10.30.2
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY question-editor/package.json question-editor/
COPY content-editor/package.json content-editor/
RUN --mount=type=cache,target=/pnpm/store pnpm install --frozen-lockfile --store-dir=/pnpm/store
COPY --chown=node:node . .
RUN chown node:node /app /app/public
USER node
RUN pnpm build

FROM node:24.21.0-bookworm-slim
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000 LEARNIFY_API_ORIGIN=http://server:8080
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
COPY --from=build --chown=node:node /app/public ./public
USER node
EXPOSE 3000
CMD ["node", "server.js"]
