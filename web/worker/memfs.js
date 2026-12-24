// A small in-memory file system behind globalThis.fs, which Go's js/wasm port
// uses. The engine writes its temporary files here; nothing touches disk.
(() => {
  const DIR = 0o040000, FILE = 0o100000;
  const nodes = new Map([["/", dir()], ["/tmp", dir()]]);
  const fds = new Map();
  let nextFd = 100, console_ = "";

  function dir() { return { mode: DIR | 0o700, data: new Uint8Array(0), size: 0 }; }
  function fail(code) { const e = new Error(code); e.code = code; return e; }
  function norm(path) {
    const parts = [];
    for (const p of path.split("/")) {
      if (p === "..") parts.pop();
      else if (p && p !== ".") parts.push(p);
    }
    return "/" + parts.join("/");
  }
  function node(path) {
    const n = nodes.get(norm(path));
    if (!n) throw fail("ENOENT");
    return n;
  }
  function handle(fd) {
    const h = fds.get(fd);
    if (!h) throw fail("EBADF");
    return h;
  }
  function children(path) {
    const prefix = norm(path).replace(/\/?$/, "/");
    return [...nodes.keys()].filter((k) => k !== prefix && k.startsWith(prefix) && !k.slice(prefix.length).includes("/")).map((k) => k.slice(prefix.length));
  }
  function stats(n) {
    return {
      dev: 0, ino: 0, mode: n.mode, nlink: 1, uid: 0, gid: 0, rdev: 0, size: n.size,
      blksize: 4096, blocks: Math.ceil(n.size / 512), atimeMs: 0, mtimeMs: 0, ctimeMs: 0,
      isDirectory: () => (n.mode & DIR) !== 0,
    };
  }
  function resize(n, size) {
    if (size > n.data.length) {
      const grown = new Uint8Array(Math.max(size, n.data.length * 2));
      grown.set(n.data.subarray(0, n.size));
      n.data = grown;
    } else if (size < n.size) n.data.fill(0, size, n.size);
    n.size = size;
  }
  function print(bytes) {
    console_ += new TextDecoder().decode(bytes);
    const end = console_.lastIndexOf("\n");
    if (end >= 0) { console.log(console_.slice(0, end)); console_ = console_.slice(end + 1); }
  }
  const call = (callback, fn) => {
    let value;
    try { value = fn(); } catch (e) { callback(e); return; }
    callback(null, value);
  };
  const constants = { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };

  globalThis.fs = {
    constants,
    writeSync(fd, buf) { print(buf); return buf.length; },
    open(path, flags, mode, cb) {
      call(cb, () => {
        path = norm(path);
        let n = nodes.get(path);
        if (n && flags & constants.O_CREAT && flags & constants.O_EXCL) throw fail("EEXIST");
        if (!n) {
          if (!(flags & constants.O_CREAT)) throw fail("ENOENT");
          node(path.slice(0, path.lastIndexOf("/")) || "/");
          n = { mode: FILE | mode, data: new Uint8Array(0), size: 0 };
          nodes.set(path, n);
        }
        if (flags & constants.O_TRUNC) resize(n, 0);
        fds.set(nextFd, { node: n, path, pos: 0, append: !!(flags & constants.O_APPEND) });
        return nextFd++;
      });
    },
    close(fd, cb) { call(cb, () => { handle(fd); fds.delete(fd); }); },
    read(fd, buffer, offset, length, position, cb) {
      call(cb, () => {
        const h = handle(fd), at = position ?? h.pos;
        const n = Math.max(0, Math.min(length, h.node.size - at));
        buffer.set(h.node.data.subarray(at, at + n), offset);
        if (position === null) h.pos = at + n;
        return n;
      });
    },
    write(fd, buffer, offset, length, position, cb) {
      call(cb, () => {
        const bytes = buffer.subarray(offset, offset + length);
        if (fd === 1 || fd === 2) { print(bytes); return length; }
        const h = handle(fd), at = position ?? (h.append ? h.node.size : h.pos);
        if (at + length > h.node.size) resize(h.node, at + length);
        h.node.data.set(bytes, at);
        if (position === null) h.pos = at + length;
        return length;
      });
    },
    fstat(fd, cb) { call(cb, () => stats(handle(fd).node)); },
    stat(path, cb) { call(cb, () => stats(node(path))); },
    lstat(path, cb) { call(cb, () => stats(node(path))); },
    mkdir(path, perm, cb) {
      call(cb, () => {
        if (nodes.has(norm(path))) throw fail("EEXIST");
        nodes.set(norm(path), dir());
      });
    },
    readdir(path, cb) { call(cb, () => (node(path), children(path))); },
    unlink(path, cb) {
      call(cb, () => {
        if (node(path).mode & DIR) throw fail("EISDIR");
        nodes.delete(norm(path));
      });
    },
    rmdir(path, cb) {
      call(cb, () => {
        if (!(node(path).mode & DIR)) throw fail("ENOTDIR");
        if (children(path).length) throw fail("ENOTEMPTY");
        nodes.delete(norm(path));
      });
    },
    chmod(path, mode, cb) { call(cb, () => { node(path); }); },
    fsync(fd, cb) { call(cb, () => { handle(fd); }); },
    ftruncate(fd, length, cb) { call(cb, () => resize(handle(fd).node, length)); },
  };
})();
