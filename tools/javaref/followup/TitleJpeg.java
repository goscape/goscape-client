import java.awt.Container;
import java.awt.Image;
import java.awt.MediaTracker;
import java.awt.Toolkit;
import java.awt.image.BufferedImage;
import java.awt.image.PixelGrabber;
import java.io.File;
import java.io.PrintStream;
import java.nio.file.Files;
import java.util.Random;
import java.util.zip.CRC32;

import javax.imageio.ImageIO;

/**
 * The title picture: what Pix32(byte[], Component) gets out of a JPEG. Makes a
 * picture with slopes, edges and noise, writes it as a JPEG like title.dat
 * (baseline, colours at half the size) and prints the CRC-32 of each row as the
 * constructor's own statements decode it.
 *
 * java -Djava.awt.headless=true TitleJpeg <out.jpg> <out.txt>
 * or, for a JPEG that exists: TitleJpeg <in.jpg> <out.txt> keep
 */
public class TitleJpeg {
	public static void main(String[] args) throws Exception {
		File file = new File(args[0]);
		if (args.length < 3) {
			int w = 75, h = 53; // neither is a whole number of blocks, and both are odd
			BufferedImage picture = new BufferedImage(w, h, BufferedImage.TYPE_INT_RGB);
			Random random = new Random(1);
			for (int y = 0; y < h; y++) {
				for (int x = 0; x < w; x++) {
					int rgb = x * 255 / w << 16 | y * 255 / h << 8 | (x + y) * 255 / (w + h);
					if (x / 11 % 3 == 1 && y / 9 % 2 == 0) {
						rgb = (x / 11 * 0x5A31F7 ^ y / 9 * 0x1F35A9) & 0xFFFFFF;
					} else if (y > 35 && x > 40) {
						rgb = random.nextInt(0x1000000);
					}
					picture.setRGB(x, y, rgb);
				}
			}
			ImageIO.write(picture, "jpg", file);
		}
		byte[] src = Files.readAllBytes(file.toPath());

		// the statements of Pix32(byte[], Component)
		Image image = Toolkit.getDefaultToolkit().createImage(src);
		MediaTracker tracker = new MediaTracker(new Container());
		tracker.addImage(image, 0);
		tracker.waitForAll();
		int wi = image.getWidth(null);
		int hi = image.getHeight(null);
		int[] data = new int[wi * hi];
		PixelGrabber grabber = new PixelGrabber(image, 0, 0, wi, hi, data, 0, wi);
		grabber.grabPixels();

		try (PrintStream out = new PrintStream(args[1])) {
			for (int y = 0; y < hi; y++) {
				CRC32 crc = new CRC32();
				for (int x = 0; x < wi; x++) {
					int v = data[y * wi + x];
					crc.update(new byte[] { (byte) (v >> 24), (byte) (v >> 16), (byte) (v >> 8), (byte) v });
				}
				out.printf("%08x%n", crc.getValue());
			}
		}
		System.out.println(wi + "x" + hi);
	}
}
