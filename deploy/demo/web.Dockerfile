FROM node:24.21.0-bookworm-slim
ENV NEXT_TELEMETRY_DISABLED=1 LEARNIFY_API_ORIGIN=http://server:8080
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
CMD ["node", "node_modules/next/dist/bin/next", "start", "-H", "0.0.0.0"]
