# Derived dev image for PNut-Fusion.
#
# A native, cross-platform Spin/Spin2 compiler for the Propeller P1 and P2,
# written in Go. Everything the agent needs to write, test and cross-compile it
# is BAKED here rather than run from postCreateCommand, so it survives
# "Dev Containers: Rebuild Container": the pinned Go tools, Node (for the
# filesystem MCP server's npx), the pnut-ts reference compiler, and the shell
# environment.
#
# ⚠️ NO HARDWARE REACHES THIS CONTAINER. Docker Desktop on macOS forwards no USB
# and the compose file passes no devices, so downloading to and running on a
# Propeller board stays on the Mac. Compiling, testing and cross-compiling
# happen here; built binaries reach the host through the workspace bind mount.
#
# Go 1.27 (the current stable release) on bookworm, user `vscode` (the base
# image's own user).
FROM mcr.microsoft.com/devcontainers/go:1.27-bookworm

# --- git: workspace trust + baked identity -----------------------------------
# The workspace arrives over a virtiofs bind mount whose uid attribution is
# occasionally transient -- the same path can report uid 1000 one moment and a
# different uid the next with nothing changed on disk. Git's ownership check
# then refuses with "detected dubious ownership" and every git query in the tree
# fails. Intermittently, which is worse than always: it makes gates that
# discover their inputs with `git ls-files` report green having read nothing.
#
# Scoped to /workspaces/* rather than '*' so the check stays live elsewhere.
# A trailing /* matches at any depth.
RUN git config --system --add safe.directory '/workspaces/*'

# Identity is BAKED here rather than bind-mounted from the host's ~/.gitconfig.
#
# A single-FILE bind mount pins the source inode. macOS rewrites ~/.gitconfig by
# rename -- `git config --global` does, and so does every editor's atomic save --
# which produces a NEW inode, leaving the container's mount pointed at the old
# unlinked one. The container then reads frozen content until it is recreated.
# DIRECTORY mounts (e.g. .ssh) are immune, because each lookup inside them
# resolves fresh.
#
# Only the portable subset is baked. The host config's remaining blocks are
# macOS-only and are inert or harmful under Linux: credential.helper=osxkeychain
# (no such helper here -- VS Code installs its own); filter.lfs and filter.media
# with required=true (neither binary is installed, which is a hard checkout
# failure in any repo that tracks LFS paths); and merge/difftools under
# /Applications.
#
# System scope, not --global: /etc/gitconfig is root-owned, baked, and survives
# a rebuild. VS Code appends its credential helper to the same file at
# container start; the two coexist.
RUN git config --system user.name 'Stephen M Moraco' \
    && git config --system user.email 'stephen@ironsheep.biz' \
    && git config --system push.default simple \
    && git config --system push.followTags false \
    && git config --system pull.rebase false

# --- ...and the system config must be the one that actually wins ------------
# The Dev Containers extension COPIES the host ~/.gitconfig into the container
# at every start. Git precedence is system < global < local, so that copy would
# outrank the bake above, and it carries the harmful blocks named there.
#
# devcontainer.json's containerEnv sets GIT_CONFIG_GLOBAL to the file created
# here, so git reads ONLY this file as global and ignores ~/.gitconfig. The copy
# still lands and is never read -- no race with the extension. Every live
# setting in the host file is already baked above, and VS Code writes its
# credential helper to both, so nothing is lost.
#
# Created here so it exists and is user-owned: a `git config --global ...` then
# lands somewhere container-local and harmless instead of re-shadowing the bake.
RUN mkdir -p /home/vscode/.config/git \
    && printf '%s\n' \
       '# Container-local GLOBAL git config.' \
       '#' \
       '# GIT_CONFIG_GLOBAL points here (devcontainer.json containerEnv) so that' \
       '# the host ~/.gitconfig, which the VS Code Dev Containers extension copies' \
       '# into this container at every start, is IGNORED rather than shadowing the' \
       '# identity baked into /etc/gitconfig. Put container-only overrides here;' \
       '# keeping it empty is the preference.' \
       > /home/vscode/.config/git/config \
    && chown -R vscode:vscode /home/vscode/.config

# --- unzip + jq --------------------------------------------------------------
# unzip unpacks the pnut-ts zip below; jq is for inspecting JSON tool output.
#
# The base image ships a Yarn apt source (dl.yarnpkg.com) whose signing key no
# longer verifies (NO_PUBKEY 62D54FD4003F6525), and an unsigned source makes
# `apt-get update` exit 100 and fail the build. Nothing here uses Yarn, so every
# apt file naming that host is dropped before the first `apt-get update`.
RUN grep -rIl 'dl\.yarnpkg\.com' /etc/apt 2>/dev/null | xargs -r rm -f; \
    apt-get update && export DEBIAN_FRONTEND=noninteractive \
    && apt-get -y install --no-install-recommends \
        unzip \
        jq \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# --- Go tools, pinned --------------------------------------------------------
# Pinned, never @latest: a tool whose `go` directive is newer than the base
# image's Go hard-fails to install, and an `|| true` would hide it (the fleet
# hit exactly that with gopls on Go 1.25). Each pin was checked against its
# go.mod: gopls v0.24.0 needs go 1.27.0, golangci-lint v2.14.0 needs 1.26.0,
# delve v1.27.2 needs 1.25.0 -- all satisfied by this base. To upgrade: bump
# the pin, check its go.mod, rebuild. `--version` runs as a build-time smoke
# test. The build and module caches are dropped afterwards; only the binaries
# in /go/bin are needed.
RUN go install golang.org/x/tools/gopls@v0.24.0 \
    && go install github.com/go-delve/delve/cmd/dlv@v1.27.2 \
    && go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 \
    && go version \
    && gopls version \
    && dlv version \
    && golangci-lint version \
    && go clean -cache -modcache

# CGO_ENABLED is deliberately left at the Go default (1): `go test -race` needs
# cgo, and the base image carries gcc. Cross-compiles set CGO_ENABLED=0 on the
# command line, as the release builds do.
ENV GOPROXY=https://proxy.golang.org,direct

# The module cache lives under /go and is written by the vscode user (uid 1000).
RUN mkdir -p /go/pkg/mod && chown -R vscode:vscode /go

# --- Node.js (LTS) -----------------------------------------------------------
# Node gives the `filesystem` MCP server its `npx`. Copied from the official
# image rather than added as a devcontainer `feature`: a feature makes the Dev
# Containers extension build from a generated Dockerfile in the macOS temp
# folder, which buildx >= 0.37.2 refuses to read. To upgrade, bump the tag.
# `--version` runs as a build-time smoke test.
COPY --from=node:24-bookworm-slim /usr/local/bin/node /usr/local/bin/node
COPY --from=node:24-bookworm-slim /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -sf ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && ln -sf ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx \
    && node --version \
    && npm --version \
    && npx --version

# --- pnut-ts reference compiler ----------------------------------------------
# PNut-Fusion reimplements pnut-ts in Go, so pnut-ts is the reference its P2
# output is compared against.
#
# The version is discovered, not typed: the glob takes every zip present and the
# sort picks the highest, so dropping a newer zip in .devcontainer/ and
# rebuilding is the whole upgrade. The chosen zip is echoed into the build log,
# and `pnut-ts --version` runs as a build-time smoke test so a bad binary fails
# the layer rather than the first compile. The zip is gitignored.
#
# NOTE: the zip is linux-arm64 (Apple Silicon host). Re-point the COPY glob if
# building on an x64 host.
COPY pnut-ts-linux-arm64-*.zip /tmp/pnut/
RUN cd /tmp/pnut \
    && ZIP="$(ls pnut-ts-linux-arm64-*.zip | sort -V | tail -1)" \
    && echo "Baking pnut-ts from ${ZIP}" \
    && unzip -oq "$ZIP" \
    && cp "${ZIP%.zip}/pnut_ts/pnut-ts" /usr/local/bin/pnut-ts \
    && chmod +x /usr/local/bin/pnut-ts \
    && mkdir -p /opt/pnut-ts-docs \
    && find "${ZIP%.zip}/pnut_ts" -maxdepth 1 -type f \
         ! -name 'pnut-ts' ! -name 'pnut_ts' -exec cp {} /opt/pnut-ts-docs/ \; \
    && cd / && rm -rf /tmp/pnut \
    && pnut-ts --version

# --- FlexProp CLI (flexspin / flexcc / loadp2 / proploader) ------------------
# linux-arm64 build of the FlexProp command-line tools (statically linked, no
# Tcl/Tk GUI), from a gitignored zip like pnut-ts above. Unpacks to
# /opt/flexprop (bin/ + include/; flexspin finds include/ next to bin/) and
# puts /opt/flexprop/bin on PATH. Only flexspin/flexcc are useful here:
# loadp2/proploader need a P2 attached.
COPY flexprop-linux-arm64-*.zip /tmp/flexprop/
RUN cd /tmp/flexprop \
    && ZIP="$(ls flexprop-linux-arm64-*.zip | sort -V | tail -1)" \
    && echo "Baking FlexProp from ${ZIP}" \
    && rm -rf /opt/flexprop \
    && unzip -oq "$ZIP" -d /opt \
    && cd / && rm -rf /tmp/flexprop \
    && /opt/flexprop/bin/flexspin --version
ENV PATH="/opt/flexprop/bin:${PATH}"

# --- shell environment: aliases, PATH ----------------------------------------
# COPY-ed from the build context, NOT `cat`-ed out of /workspaces/<project> at
# runtime: that hard-codes the workspace folder name and breaks silently the
# moment a mount path changes.
COPY --chown=vscode:vscode bashrc /tmp/project-bashrc
RUN cat /tmp/project-bashrc >> /home/vscode/.bashrc \
    && rm /tmp/project-bashrc
