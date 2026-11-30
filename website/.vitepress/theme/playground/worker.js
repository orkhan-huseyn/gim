// The playground worker compiles and runs one Pun program per message, all in
// WebAssembly: pun.wasm lowers it to Go, Go's own compile.wasm and link.wasm
// build it, and the program runs here. The Go programs share the in-memory
// file system below; standard library archives load on first open.
//
// In:  { base, source, translate }   base is the URL of the playground assets;
//      translate stops once the Go source is ready, without building or running
// Out: { kind: 'stdout' | 'stderr' | 'status' | 'go', text } and { kind: 'done', text }

let base = ''
let sink = () => {} // receives what programs write to stdout and stderr

// The file system that wasm_exec.js hands to Go. Paths are absolute.
const files = new Map() // path -> Uint8Array
const dirs = new Set(['/'])
const fds = new Map() // fd -> { path, pos }
let nextFd = 3
let stdPkgs = new Set() // import paths that have an archive under /pkg/

const C = { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 }

function fsError(code) {
  const err = new Error(code)
  err.code = code
  return err
}

function parent(path) {
  return path.slice(0, path.lastIndexOf('/')) || '/'
}

// load fetches a standard library archive the first time it is needed.
async function load(path) {
  if (files.has(path) || !path.startsWith('/pkg/') || !path.endsWith('.a')) return
  if (!stdPkgs.has(path.slice(5, -2))) return
  const res = await fetch(base + path.slice(1))
  if (!res.ok) throw fsError('EIO')
  files.set(path, new Uint8Array(await res.arrayBuffer()))
}

function stat(path) {
  const isDir = dirs.has(path)
  if (!isDir && !files.has(path)) throw fsError('ENOENT')
  const size = isDir ? 0 : files.get(path).length
  return {
    dev: 0, ino: 0, mode: isDir ? 0o40755 : 0o100644, nlink: 1, uid: 0, gid: 0, rdev: 0,
    size, blksize: 4096, blocks: Math.ceil(size / 512), atimeMs: 0, mtimeMs: 0, ctimeMs: 0,
    isDirectory: () => isDir,
  }
}

// call runs an fs operation, async or not, and reports to a Node-style callback.
function call(cb, fn) {
  Promise.resolve().then(fn).then((v) => cb(null, v), (err) => cb(err))
}

function writeAt(path, buf, pos) {
  let data = files.get(path)
  if (pos + buf.length > data.length) {
    const grown = new Uint8Array(Math.max(pos + buf.length, data.length * 2))
    grown.set(data)
    data = grown
  }
  data.set(buf, pos)
  files.set(path, data)
}

// Files grow by doubling, so their real sizes live apart from their buffers.
const sizes = new Map()
const sizeOf = (path) => sizes.get(path) ?? files.get(path).length
function contents(path) {
  return files.get(path).subarray(0, sizeOf(path))
}

const decoder = new TextDecoder()
globalThis.fs = {
  constants: C,
  writeSync(fd, buf) {
    sink(fd === 2 ? 'stderr' : 'stdout', decoder.decode(buf))
    return buf.length
  },
  write(fd, buf, offset, length, position, cb) {
    call(cb, () => {
      buf = buf.subarray(offset, offset + length)
      if (fd === 1 || fd === 2) return this.writeSync(fd, buf)
      const f = fds.get(fd)
      if (!f) throw fsError('EBADF')
      const size = sizeOf(f.path)
      const pos = position ?? (f.append ? size : f.pos)
      writeAt(f.path, buf, pos)
      sizes.set(f.path, Math.max(size, pos + buf.length))
      if (position === null) f.pos = pos + buf.length
      return buf.length
    })
  },
  read(fd, buf, offset, length, position, cb) {
    call(cb, () => {
      if (fd === 0) return 0 // stdin is empty
      const f = fds.get(fd)
      if (!f) throw fsError('EBADF')
      const pos = position ?? f.pos
      const chunk = contents(f.path).subarray(pos, pos + length)
      buf.set(chunk, offset)
      if (position === null) f.pos = pos + chunk.length
      return chunk.length
    })
  },
  open(path, flags, mode, cb) {
    call(cb, async () => {
      await load(path)
      const exists = files.has(path) || dirs.has(path)
      if (exists && flags & C.O_CREAT && flags & C.O_EXCL) throw fsError('EEXIST')
      if (!exists) {
        if (!(flags & C.O_CREAT)) throw fsError('ENOENT')
        if (!dirs.has(parent(path))) throw fsError('ENOENT')
        files.set(path, new Uint8Array(0))
        sizes.delete(path)
      }
      if (flags & C.O_TRUNC && files.has(path)) sizes.set(path, 0)
      const fd = nextFd++
      fds.set(fd, { path, pos: 0, append: !!(flags & C.O_APPEND) })
      return fd
    })
  },
  close(fd, cb) {
    call(cb, () => { fds.delete(fd) })
  },
  fstat(fd, cb) {
    call(cb, () => {
      const f = fds.get(fd)
      if (!f) throw fsError('EBADF')
      return { ...stat(f.path), size: dirs.has(f.path) ? 0 : sizeOf(f.path) }
    })
  },
  stat(path, cb) {
    call(cb, async () => {
      await load(path)
      const st = stat(path)
      return files.has(path) ? { ...st, size: sizeOf(path) } : st
    })
  },
  lstat(path, cb) { this.stat(path, cb) },
  readdir(path, cb) {
    call(cb, () => {
      if (!dirs.has(path)) throw fsError('ENOTDIR')
      const prefix = path === '/' ? '/' : path + '/'
      const names = new Set()
      for (const p of [...files.keys(), ...dirs]) {
        if (p.startsWith(prefix) && p !== path) names.add(p.slice(prefix.length).split('/')[0])
      }
      return [...names]
    })
  },
  mkdir(path, perm, cb) {
    call(cb, () => {
      if (dirs.has(path) || files.has(path)) throw fsError('EEXIST')
      if (!dirs.has(parent(path))) throw fsError('ENOENT')
      dirs.add(path)
    })
  },
  unlink(path, cb) {
    call(cb, () => {
      if (!files.delete(path)) throw fsError('ENOENT')
      sizes.delete(path)
    })
  },
  rmdir(path, cb) {
    call(cb, () => {
      if (!dirs.delete(path)) throw fsError('ENOENT')
    })
  },
  rename(from, to, cb) {
    call(cb, () => {
      if (!files.has(from)) throw fsError('ENOENT')
      files.set(to, files.get(from))
      sizes.set(to, sizeOf(from))
      files.delete(from)
      sizes.delete(from)
    })
  },
  ftruncate(fd, length, cb) {
    call(cb, () => {
      const f = fds.get(fd)
      if (!f) throw fsError('EBADF')
      if (length > files.get(f.path).length) writeAt(f.path, new Uint8Array(0), length)
      files.get(f.path).fill(0, length)
      sizes.set(f.path, length)
    })
  },
  fsync(fd, cb) { cb(null) },
  chmod(path, mode, cb) { cb(null) },
  fchmod(fd, mode, cb) { cb(null) },
  utimes(path, atime, mtime, cb) { cb(null) },
}
globalThis.process = {
  getuid: () => -1, getgid: () => -1, geteuid: () => -1, getegid: () => -1,
  getgroups: () => [], pid: -1, ppid: -1, umask: () => 0o22,
  cwd: () => '/w', chdir: () => {},
}

let ready // resolves once wasm_exec.js and the archive list have loaded
const modules = new Map() // url -> compiled WebAssembly.Module

function setup() {
  importScripts(base + 'wasm_exec.js')
  return fetch(base + 'pkg/list.txt')
    .then((r) => r.text())
    .then((list) => {
      stdPkgs = new Set(list.split('\n').filter(Boolean))
      dirs.add('/pkg')
      const importcfg = [...stdPkgs].map((p) => `packagefile ${p}=/pkg/${p}.a`).join('\n')
      files.set('/importcfg', new TextEncoder().encode(importcfg + '\n'))
    })
}

function tool(name) {
  if (!modules.has(name)) modules.set(name, WebAssembly.compileStreaming(fetch(base + name)))
  return modules.get(name)
}

// exec runs a Go program to completion and returns its exit code.
async function exec(module, args) {
  const go = new Go()
  go.argv = args
  go.env = { GOOS: 'js', GOARCH: 'wasm', HOME: '/w', TMPDIR: '/tmp' }
  let code = 0
  go.exit = (c) => { code = c }
  const instance = await WebAssembly.instantiate(await module, go.importObject)
  await go.run(instance)
  return code
}

// build builds and runs the program in /w/main.pun and returns how it
// ended. Compiler output goes to the page as stderr; the generated Go goes as go.
async function build(translate) {
  const steps = [
    ['Compiling Pun', 'pun.wasm', ['pun', '/pkg', '/w/main.pun', '/w/main.go']],
    ['Compiling Go', 'compile.wasm', ['compile', '-o', '/w/main.a', '-p', 'main', '-complete', '-importcfg', '/importcfg', '-pack', '/w/main.go']],
    ['Linking', 'link.wasm', ['link', '-o', '/w/main.wasm', '-importcfg', '/importcfg', '-buildmode=exe', '/w/main.a']],
  ]
  for (const [status, name, args] of steps) {
    post({ kind: 'status', text: status + '…' })
    if ((await exec(tool(name), args)) !== 0) return 'Build failed.'
    if (name === 'pun.wasm') {
      post({ kind: 'go', text: decoder.decode(contents('/w/main.go')) })
      if (translate) return 'Done.'
    }
  }
  post({ kind: 'status', text: 'Running…' })
  const code = await exec(WebAssembly.compile(contents('/w/main.wasm')), ['main'])
  return code === 0 ? 'Done.' : `Exited with code ${code}.`
}

const post = (msg) => self.postMessage(msg)

self.onmessage = async ({ data }) => {
  base = data.base
  ready ??= setup()
  let text = 'Failed.'
  try {
    await ready
    for (const p of [...files.keys()]) {
      if (p.startsWith('/w/')) files.delete(p), sizes.delete(p)
    }
    dirs.add('/w').add('/tmp')
    files.set('/w/main.pun', new TextEncoder().encode(data.source))
    sink = (kind, text) => post({ kind, text })
    text = await build(data.translate)
  } catch (err) {
    post({ kind: 'stderr', text: String(err) + '\n' })
  }
  post({ kind: 'done', text })
}
