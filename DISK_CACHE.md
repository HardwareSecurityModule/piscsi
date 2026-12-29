# PiSCSI disk cache controls

This fork builds on PiSCSI v26.08.01. Use the **daemon and Go web interface from the same branch**. The web interface needs the new FLUSH_DISKS operation. An older daemon will reject it and the web interface will stop disk image downloads.

## Saving and backing up a disk

1. Finish saving on the sampler. Wait for its disk activity to stop.
2. After two seconds without sector reads or writes on that image, PiSCSI writes pending changes to the image file. The browser can be closed. Each disk has its own timer.
3. To write immediately, click **Flush disk caches** below the attached devices. Wait for the confirmation. All attached disk images stay connected.
4. To back up an image, click its download link. The web interface requests the same flush before serving the file. A separate button press is optional. Keep the sampler idle until the download finishes.

If the daemon cannot confirm the flush, the download stops with HTTP 503. Check free space, file permissions and the daemon log. Keep the disk attached while resolving a write error. Dirty sectors remain in memory for a retry while the cache is active. Downloads from the shared and configuration folders skip the flush.

## Scope and timing

The daemon checks deadlines between SCSI commands, roughly every 100 ms. Ongoing transfers can delay the check. A new read or write to the same disk restarts its two-second wait. The manual and download paths wait for the current SCSI command and request write-back even if the timer has yet to expire.

The flush closes the image file stream and checks for write errors. Linux can still buffer writes to the storage device. Shut the Pi down cleanly before removing power. Downloads are live file reads, so a save started during a download could change the file partway through. A host-side copy made outside the web interface should follow a successful manual flush or the idle interval.

## Hardware verification with a spare image

Use a disposable disk copy with a known starting checksum. Keep any personal library separate. Record the SCSI ID and LUN before testing.

- **Idle timer** — Save a uniquely named sample and program. Leave the web page closed. After three quiet seconds, inspect a host-side copy directly without using the web download, which would itself request a flush. Confirm the saved files and sample contents.
- **Button** — Save a second change, press **Flush disk caches** and check the confirmation and a fresh host-side copy. Verify the original ID and LUN are still attached.
- **Download** — Save another change and request the disk image immediately after the sampler finishes. Verify the downloaded copy contains that change. Reload the copy separately and audition the sample.
- **Repeated saves** — Repeat with a long sample, a small edit and a second disk attached. Confirm continued playback, unchanged attachments and no SCSI timeouts.

The branch's automated checks exercise a disposable 2 MiB image, write failure and retry, manual web feedback, download ordering and failed flushes. Physical SCSI timing needs a separate rack test.
