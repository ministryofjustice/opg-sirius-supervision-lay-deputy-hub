FROM cypress/included:15.21.2@sha256:ed569d6dd485deec4aed62269687c166c34d0fb78153d90b694d9b044a1a9450

WORKDIR /root

COPY cypress/package.json .
COPY cypress/package-lock.json .
RUN npm ci --ignore-scripts

ENV CYPRESS_VIDEO=false
ENV CYPRESS_baseUrl=http://lay-deputy-hub:1234

COPY cypress .
