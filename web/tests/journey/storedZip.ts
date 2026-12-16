/**
 * storedZip — the smallest honest ZIP writer (method "stored", no
 * compression): local headers, a central directory, the end record, and the
 * CRC-32 of each entry. For journey fixtures that need a REAL zip file the
 * ingest stores and a reader can list (`unzip -l`) without a binary fixture
 * under the repo — the vendored viewer reads the attachment's TYPE, never
 * its bytes, so a stored two-entry archive is all a trace stub needs.
 */
export function storedZip(entries: Record<string, string>): Buffer {
  const crcTable = new Uint32Array(256)
  for (let n = 0; n < 256; n++) {
    let c = n
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
    crcTable[n] = c >>> 0
  }
  const crc32 = (buf: Buffer): number => {
    let crc = 0xffffffff
    for (const byte of buf) crc = crcTable[(crc ^ byte) & 0xff] ^ (crc >>> 8)
    return (crc ^ 0xffffffff) >>> 0
  }
  const u16 = (n: number): Buffer => {
    const b = Buffer.alloc(2)
    b.writeUInt16LE(n & 0xffff)
    return b
  }
  const u32 = (n: number): Buffer => {
    const b = Buffer.alloc(4)
    b.writeUInt32LE(n >>> 0)
    return b
  }
  // DOS date/time: 1980-01-01 00:00:00 — a fixed stamp keeps the fixture's
  // bytes (and so the attachment's hash) stable across runs
  const dosTime = 0
  const dosDate = (1 << 5) | 1
  const local: Buffer[] = []
  const central: Buffer[] = []
  const count = Object.keys(entries).length
  let offset = 0
  for (const [name, text] of Object.entries(entries)) {
    const nameBuf = Buffer.from(name, 'utf8')
    const data = Buffer.from(text, 'utf8')
    const crc = crc32(data)
    local.push(
      u32(0x04034b50), u16(20), u16(0), u16(0), u16(dosTime), u16(dosDate), u32(crc), u32(data.length), u32(data.length), u16(nameBuf.length), u16(0), nameBuf, data,
    )
    central.push(
      u32(0x02014b50), u16(20), u16(20), u16(0), u16(0), u16(dosTime), u16(dosDate), u32(crc), u32(data.length), u32(data.length), u16(nameBuf.length), u16(0), u16(0), u16(0), u16(0), u32(0), u32(offset), nameBuf,
    )
    offset += 30 + nameBuf.length + data.length
  }
  const centralBuf = Buffer.concat(central)
  const end = Buffer.concat([u32(0x06054b50), u16(0), u16(0), u16(count), u16(count), u32(centralBuf.length), u32(offset), u16(0)])
  return Buffer.concat([...local, centralBuf, end])
}
