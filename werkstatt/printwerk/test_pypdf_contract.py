"""Synthetic, standalone test of pypdf's page-ownership contract."""
import io
import unittest
from importlib.metadata import version
from pypdf import PdfReader, PdfWriter, Transformation
from pypdf.errors import DeprecationError
from pypdf.generic import DecodedStreamObject


def as_pdf(writer):
    out = io.BytesIO()
    writer.write(out)
    return out.getvalue()


def reader_with_rectangle():
    writer = PdfWriter()
    page = writer.add_blank_page(width=100, height=100)
    stream = DecodedStreamObject()
    stream.set_data(b"q 0 0 1 rg 10 10 20 30 re f Q\n")
    page.replace_contents(stream)
    return PdfReader(io.BytesIO(as_pdf(writer)))


class PdfContract(unittest.TestCase):
    def test_exact_library_version(self):
        self.assertEqual(version('pypdf'), '7.4.0')

    def test_reader_owned_target_is_rejected(self):
        source = reader_with_rectangle()
        target = reader_with_rectangle()
        with self.assertRaises(DeprecationError):
            target.pages[0].merge_transformed_page(source.pages[0], Transformation().translate(5, 5))

    def test_writer_owned_target_can_merge_and_roundtrip(self):
        source = reader_with_rectangle()
        base = reader_with_rectangle()
        original = source.pages[0].get_contents().get_data()
        writer = PdfWriter()
        target = writer.add_page(base.pages[0])
        target.merge_transformed_page(source.pages[0], Transformation().translate(5, 5))
        target.merge_transformed_page(source.pages[0], Transformation().translate(40, 0))
        output = PdfReader(io.BytesIO(as_pdf(writer)))
        self.assertEqual(len(output.pages), 1)
        self.assertEqual(float(output.pages[0].mediabox.width), 100)
        content = output.pages[0].get_contents().get_data()
        self.assertGreaterEqual(content.count(b'10 10 20 30 re'), 3)
        self.assertEqual(source.pages[0].get_contents().get_data(), original)


if __name__ == '__main__':
    unittest.main()
