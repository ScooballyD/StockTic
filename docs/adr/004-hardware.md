# ADR-004 · Indoor ticker hardware

**One-panel prototype hardware acquired** · [M0-T04](../ROADMAP.md#m0-tasks) · Physical verification pending

## Context

Target a 24–36 inch indoor ticker, 32 pixels tall, within $150–$300 total. Start with [Raspberry Pi LED Matrix Display](https://www.youtube.com/watch?v=zAU_l-wHP1Y) for a visual introduction. The owner will judge legibility from the intended viewing position.

## Prototype decision

On 2026-12-29 the owner selected one [Waveshare RGB-Matrix-P4-64x32](https://www.waveshare.com/wiki/RGB-Matrix-P4-64x32) for close viewing in a 10 × 10 ft office. The [Amazon listing](https://www.amazon.com/dp/B0B3W1PFY6?th=1) showed $28.78.

The 4 mm panel measures 256 × 128 mm with 64 × 32 pixels, HUB75 and 1/16 scan. Allow 5 V at 4 A per panel. If testing passes, three matching panels could provide 192 × 32 pixels across 30.2 × 5.0 inches. Recheck power, mounting and refresh performance before expansion. Only one panel is planned now.

## Adapter and power checklist

On 2026-12-29 the owner selected the [Adafruit RGB Matrix Bonnet 3211](https://www.adafruit.com/product/3211). Its Pi 4 header, onboard level shifting and HUB75 output match the single panel on paper. Test the stock [adafruit-hat driver mapping](https://github.com/hzeller/rpi-rgb-led-matrix/blob/master/lib/Makefile) in M6. The [Bonnet guide](https://learn.adafruit.com/adafruit-rgb-matrix-bonnet-for-raspberry-pi?view=all) reports testing to 128 × 32. Validate refresh and power independently before expanding to 192 × 32.

- Budget a separate [Pi 4 USB-C supply](https://www.raspberrypi.com/products/type-c-power-supply/) rated at 5.1 V and 3 A.
- The panel specifies 5 V at 4 A (20 W). The [Adafruit supply reference](https://www.adafruit.com/product/1466) uses a 5.5 × 2.1 mm center-positive plug. Verify the actual panel revision, cable polarity, current ratings and supply headroom before powering the assembly. Do not assume the Bonnet can power the Pi or a full chain.
- Check the panel package for a 16-pin HUB75 ribbon and a four-pin VH4 power harness compatible with the Bonnet's screw terminals before ordering extra cables.

## One-panel prototype budget

The owner reports acquiring all hardware for the one-panel prototype. Plan for headless setup over Wi-Fi with the development computer.

- [x] Prototype components acquired and inventory review closed by the owner.
- [x] Delivered-cost review closed by the owner. The table remains an estimate. No final receipt total was supplied.
- [ ] Verify the included HUB75 ribbon and power harness against the [adapter and power checklist](#adapter-and-power-checklist).

| Item | US estimate |
| --- | ---: |
| Waveshare panel and Bonnet ($28.78 + $16.50) | $45.28 |
| PiShop — [Pi 4 2 GB](https://www.pishop.us/product/raspberry-pi-4-model-b-2gb/), USB-C supply, 32 GB microSD, reader, aluminum heatsinks, M2.5 standoffs and C13 cord | $102.55 |
| Amazon — Mean Well GST40A05-P1J panel supply, screwdriver set and multimeter | $34.54 |
| **Prototype including tools** | **$182.37** |

The [Waveshare package list](https://www.waveshare.com/product/rgb-matrix-p4-64x32.htm) lists a ribbon and terminal adapter. Confirm the power harness separately. Allow clearance for the Bonnet when choosing cooling. Prices exclude tax, shipping, expansion and the final enclosure. Recheck delivered totals against $300 before expanding.

## Earlier alternatives

Compare two identical 64 × 32 panels side by side. Both candidates use 1/16 scan and yield 128 × 32 pixels. Vendor dimensions and USD prices checked 2026-12-29, excluding shipping, tax, mounting gaps and frame.

| Adafruit panel | Pair width | Height | Pair cost | Remaining at $300 |
| --- | ---: | ---: | ---: | ---: |
| [5 mm pitch](https://www.adafruit.com/product/2277) | 636 mm (25.0 in) | 158 mm | $99.90 | $200.10 |
| [6 mm pitch](https://www.adafruit.com/product/2276) | 770 mm (30.3 in) | 190 mm | $149.90 | $150.10 |

Both alternatives exceed the selected panel's height. The owner preferred the slimmer 4 mm layout with room to expand.

## M0-T04 · One-panel test plan

Before assembly, verify the exact panel revision, driver and scan support, Pi model, level-shifting adapter, power paths and connector ratings. Seek independent electrical review before energizing hardware. Include mounting and enclosure costs when assessing expansion against the budget.

After separate owner approval, schedule the physical test in M6 with one panel only. No driver command is verified yet.

- [ ] Record actual parts, software versions and test distance. Verify row mapping and RGB order with a labeled synthetic pattern.
- [ ] Scroll synthetic symbols, signed percentages, EXT and the stale warning. Check readability, flicker, brightness, blanking and restoration at the intended distance.
- [ ] Run the backend and dashboard during scrolling. Measure frame timing, resource use, temperature and power. Verify unattended recovery after network loss and reboot.
- [ ] Reject unreadable output, incorrect scan patterns, unstable power or failure to recover. Record measurements and failures before considering a second panel.

## Decision boundary

The owner selects the target width and viewing distance. Keep the Pi 4 provisional until compatibility and costs are checked. Defer the host decision until the one-panel test. No purchases, physical tests, deployment or full-chain assembly are part of this planning draft.
