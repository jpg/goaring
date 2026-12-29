# Security

Goaring reads data that may come from anywhere. `Open`, `OpenPrefix`, `Reopen`, `Decode`
and `UnmarshalBinary` must return an error for any data that does not start with a valid set, and
`Open` and `UnmarshalBinary` also if anything follows it. They must never crash, never read or write outside the data, and never give a Bitmap that breaks a
later call. A case where one of them does is a security problem.

These are not, because the documentation rules them out:

- a changed file that is still a valid set, because the format has no checksum
- changing data while a Bitmap from `Open` still reads it
- using a Bitmap as a destination while another goroutine reads it

Please report a problem in private, with "Report a vulnerability" on the Security tab of
this repository. Say which version and processor you use, and attach the data if you can.

Fixes go into the latest release.
