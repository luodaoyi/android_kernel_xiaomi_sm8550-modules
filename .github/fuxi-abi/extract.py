import argparse
import hashlib
import lzma
import struct
import zlib
from pathlib import Path

from elftools.elf.elffile import ELFFile


def string_at(data, offset):
    return data[offset:data.index(b'\0', offset)].decode('ascii')


def main():
    parser = argparse.ArgumentParser(description='Extract WLAN export CRCs and base BTF from the fuxi 20261123 nightly.')
    parser.add_argument('directory', type=Path, help='Image, System.map.kallsyms, stock WLAN module and its seven provider .ko files')
    args = parser.parse_args()
    root = args.directory
    output = Path(__file__).resolve().parent
    image = (root / 'Image').read_bytes()
    symbols = {}
    for line in (root / 'System.map.kallsyms').read_text().splitlines():
        address, _, name = line.split(maxsplit=2)
        symbols[name] = int(address, 16)

    def offset(name):
        return symbols[name] - symbols['_text']

    stock = root / 'qca_cld3_kiwi_v2.ko'
    if hashlib.sha256(stock.read_bytes()).hexdigest() != 'f385b04b3bb91a67ec40036a5308c8a5a042175ccac3dab4057be4d589e4e3bb':
        raise ValueError('Reference WLAN module does not match the installed nightly')
    with stock.open('rb') as stream:
        imports = ELFFile(stream).get_section_by_name('__versions').data()
    expected = {name.rstrip(b'\0').decode(): crc for crc, name in struct.iter_unpack('<Q56s', imports)}
    exports = {}

    def record(name, crc, owner, suffix, namespace):
        if name in expected:
            if name in exports or crc != expected[name]:
                raise ValueError(f'Conflicting export or incorrect CRC for {name}')
            exports[name] = f'0x{crc:08x}\t{name}\t{owner}\tEXPORT_SYMBOL{suffix.upper()}\t{namespace}\n'

    for suffix in ('', '_gpl'):
        start = offset('__start___ksymtab' + suffix)
        stop = offset('__stop___ksymtab' + suffix)
        crcs = offset('__start___kcrctab' + suffix)
        if stop - start != 3 * (offset('__stop___kcrctab' + suffix) - crcs):
            raise ValueError('Inconsistent export and CRC table lengths')
        for index, pos in enumerate(range(start, stop, 12)):
            name_delta, ns_delta = struct.unpack_from('<ii', image, pos + 4)
            name = string_at(image, pos + 4 + name_delta)
            namespace = string_at(image, pos + 8 + ns_delta)
            crc, = struct.unpack_from('<I', image, crcs + 4 * index)
            record(name, crc, 'vmlinux', suffix, namespace)

    for module in sorted(root.glob('*.ko')):
        if module == stock:
            continue
        with module.open('rb') as stream:
            elf = ELFFile(stream)
            table = {sym.name: sym for sym in elf.get_section_by_name('.symtab').iter_symbols()}
            for name in expected:
                symbol = table.get('__ksymtab_' + name)
                if symbol is None:
                    continue
                section = elf.get_section(symbol['st_shndx']).name
                if section not in ('__ksymtab', '__ksymtab_gpl'):
                    raise ValueError(f'Unexpected export section {section}')
                crc = table['__crc_' + name]
                if crc['st_shndx'] != 'SHN_ABS':
                    raise ValueError(f'Unsupported CRC relocation for {name}')
                ns = table['__kstrtabns_' + name]
                namespace = string_at(elf.get_section(ns['st_shndx']).data(), ns['st_value'])
                record(name, crc['st_value'], module.stem, section.removeprefix('__ksymtab'), namespace)

    if expected.keys() != exports.keys() or len(exports) != 520:
        raise ValueError(f'Missing exports: {sorted(expected.keys() - exports.keys())}')
    symvers = ''.join(exports[name] for name in sorted(exports)).encode()
    (output / 'Module.symvers.xz').write_bytes(lzma.compress(symvers))
    btf = image[offset('__start_BTF'):offset('__stop_BTF')]
    if not btf.startswith(b'\x9f\xeb\x01'):
        raise ValueError('Invalid base BTF')
    (output / 'vmlinux.btf.xz').write_bytes(lzma.compress(btf))
    config_offset = image.index(b'IKCFG_ST\x1f\x8b') + len(b'IKCFG_ST')
    config = zlib.decompress(image[config_offset:], wbits=31)
    (output / 'kernel.config.xz').write_bytes(lzma.compress(config))


if __name__ == '__main__':
    main()
