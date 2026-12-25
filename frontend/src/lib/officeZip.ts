export interface ZipMember {
  method: number
  offset: number
  compressedSize: number
}

export function zipMembers(bytes: Uint8Array<ArrayBuffer>): Map<string, ZipMember> {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength)
  // End of central directory: within the last 64 KiB plus its own 22 bytes.
  let eocd = -1
  for (let i = bytes.length - 22; i >= Math.max(0, bytes.length - 22 - 0xffff); i--) {
    if (view.getUint32(i, true) === 0x06054b50) {
      eocd = i
      break
    }
  }
  if (eocd < 0) throw new Error('not a zip file')
  const count = view.getUint16(eocd + 10, true)
  let offset = view.getUint32(eocd + 16, true)
  const members = new Map<string, ZipMember>()
  const decoder = new TextDecoder()
  for (let i = 0; i < count; i++) {
    if (view.getUint32(offset, true) !== 0x02014b50) throw new Error('corrupt zip directory')
    const method = view.getUint16(offset + 10, true)
    const compressedSize = view.getUint32(offset + 20, true)
    const nameLength = view.getUint16(offset + 28, true)
    const extraLength = view.getUint16(offset + 30, true)
    const commentLength = view.getUint16(offset + 32, true)
    const localOffset = view.getUint32(offset + 42, true)
    const name = decoder.decode(bytes.subarray(offset + 46, offset + 46 + nameLength))
    members.set(name, { method, offset: localOffset, compressedSize })
    offset += 46 + nameLength + extraLength + commentLength
  }
  return members
}

export async function memberBytes(bytes: Uint8Array<ArrayBuffer>, members: Map<string, ZipMember>, name: string, limit: number): Promise<Uint8Array<ArrayBuffer> | undefined> {
  const member = members.get(name)
  if (!member) return undefined
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength)
  if (view.getUint32(member.offset, true) !== 0x04034b50) throw new Error('corrupt zip entry')
  const nameLength = view.getUint16(member.offset + 26, true)
  const extraLength = view.getUint16(member.offset + 28, true)
  const start = member.offset + 30 + nameLength + extraLength
  if (start + member.compressedSize > bytes.length) throw new Error('truncated zip entry')
  const slice = bytes.subarray(start, start + member.compressedSize)
  let raw: Uint8Array<ArrayBuffer>
  if (member.method === 0) {
    raw = slice
  } else if (member.method === 8) {
    const stream = new Blob([slice]).stream().pipeThrough(new DecompressionStream('deflate-raw'))
    if (limit === Infinity) return new Uint8Array(await new Response(stream).arrayBuffer())
    const reader = stream.getReader()
    const chunks: Uint8Array<ArrayBuffer>[] = []
    let size = 0
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break
      size += value.byteLength
      if (size > limit) {
        await reader.cancel()
        throw new Error('zip entry too large')
      }
      chunks.push(value)
    }
    raw = new Uint8Array(await new Blob(chunks).arrayBuffer())
  } else {
    throw new Error(`unsupported zip method ${member.method}`)
  }
  if (raw.byteLength > limit) throw new Error('zip entry too large')
  return raw
}

export async function memberText(bytes: Uint8Array<ArrayBuffer>, members: Map<string, ZipMember>, name: string, limit = Infinity): Promise<string | undefined> {
  const raw = await memberBytes(bytes, members, name, limit)
  return raw && new TextDecoder('utf-8').decode(raw)
}
