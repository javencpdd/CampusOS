# Build only with the verified runtime/ directory as the build context.
FROM alpine@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

ARG CAMPUSOS_REVISION
ARG CAMPUSOS_MANIFEST
LABEL org.opencontainers.image.title="CampusOS" \
      org.opencontainers.image.revision="$CAMPUSOS_REVISION" \
      org.campusos.runtime.manifest="$CAMPUSOS_MANIFEST"

WORKDIR /opt/campusos
COPY bin/server bin/campusosctl ./bin/
COPY web/ ./web/
COPY admin/ ./admin/
COPY MANIFEST.sha256 LICENSE THIRD_PARTY.txt release.json ./
COPY deploy/docker/modular/entrypoint.sh ./deploy/docker/modular/
RUN set -eu; \
    test -n "$CAMPUSOS_MANIFEST"; \
    printf '%s  MANIFEST.sha256\n' "$CAMPUSOS_MANIFEST" | sha256sum -c -; \
    awk '$2 ~ /^(bin\/(server|campusosctl)|admin\/.+|web\/.+|LICENSE|THIRD_PARTY[.]txt|release[.]json|deploy\/docker\/modular\/entrypoint[.]sh)$/' MANIFEST.sha256 > /tmp/online; \
    sha256sum -cs /tmp/online; \
    awk '{print $2}' /tmp/online | sort > /tmp/expected; \
    find . ! -type d ! -name MANIFEST.sha256 | sed 's,^\./,,' | sort > /tmp/copied; \
    cmp /tmp/expected /tmp/copied; \
    test "$(bin/campusosctl version --revision)" = "$CAMPUSOS_REVISION"; \
    mkdir -p /var/lib/campusos /mnt/campusos-backups; \
    chown 10001:10001 /var/lib/campusos /mnt/campusos-backups; \
    chmod 0700 /var/lib/campusos /mnt/campusos-backups

USER 10001:10001
EXPOSE 18100
ENTRYPOINT ["/bin/sh", "/opt/campusos/deploy/docker/modular/entrypoint.sh"]
CMD ["server"]
