// The largest flyer the server takes.
export const MAX_FLYER_BYTES = 700 * 1024;

// Tried in order until the image is small enough: the longest side and the JPEG quality.
const ATTEMPTS = [
  [1600, 0.9],
  [1600, 0.75],
  [1200, 0.75],
  [900, 0.7],
] as const;

// The size of a picture scaled down, never up, so its longest side is at most maxSide.
export function fitWithin(width: number, height: number, maxSide: number): { width: number; height: number } {
  const scale = Math.min(1, maxSide / Math.max(width, height));
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) };
}

// The picture as a JPEG small enough to upload. It is always redrawn, which also drops what a
// phone writes into a photo, such as where it was taken.
export async function shrinkFlyer(file: Blob): Promise<Blob> {
  const picture = await createImageBitmap(file).catch(() => {
    throw new Error("That file can't be read as a picture.");
  });
  try {
    for (const [maxSide, quality] of ATTEMPTS) {
      const size = fitWithin(picture.width, picture.height, maxSide);
      const canvas = document.createElement('canvas');
      canvas.width = size.width;
      canvas.height = size.height;
      const context = canvas.getContext('2d');
      if (!context) break;
      // JPEG has no transparency, which would otherwise turn black
      context.fillStyle = '#fff';
      context.fillRect(0, 0, size.width, size.height);
      context.drawImage(picture, 0, 0, size.width, size.height);
      const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality));
      if (blob && blob.size <= MAX_FLYER_BYTES) return blob;
    }
  } finally {
    picture.close();
  }
  throw new Error('The picture is too big to upload.');
}
