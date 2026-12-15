# the-bridge-inserts-article-images-itself

Rich delivery carries article images by the bridge itself: it fetches each image address, converts SVG to raster, uploads it to Telegram to a file_id, and rides that file_id in the photo block, so an unfetchable or vector image no longer refuses the whole message. The one-call multipart attach is measured dead for nested rich media; the file_id path is the documented mechanism. A fallback drops the image when the pipeline cannot deliver it.
