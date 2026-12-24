Add-Type -AssemblyName System.Drawing
function New-IconBitmap([int]$size, [bool]$on) {
    $bmp = New-Object System.Drawing.Bitmap $size, $size, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $g.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
    $g.Clear([System.Drawing.Color]::Transparent)
    $pad = [float]($size * 0.06)
    $rect = New-Object System.Drawing.RectangleF $pad, $pad, ([float]($size - 2*$pad)), ([float]($size - 2*$pad))
    $r = [float]($size * 0.26)
    $path = New-Object System.Drawing.Drawing2D.GraphicsPath
    $d = $r * 2
    $path.AddArc($rect.X, $rect.Y, $d, $d, 180, 90)
    $path.AddArc($rect.Right - $d, $rect.Y, $d, $d, 270, 90)
    $path.AddArc($rect.Right - $d, $rect.Bottom - $d, $d, $d, 0, 90)
    $path.AddArc($rect.X, $rect.Bottom - $d, $d, $d, 90, 90)
    $path.CloseFigure()
    $c1 = [System.Drawing.Color]::FromArgb(255, 99, 102, 241)
    $c2 = [System.Drawing.Color]::FromArgb(255, 168, 85, 247)
    if ($on) { $c1 = [System.Drawing.Color]::FromArgb(255, 34, 197, 94); $c2 = [System.Drawing.Color]::FromArgb(255, 16, 185, 129) }
    $brush = New-Object System.Drawing.Drawing2D.LinearGradientBrush $rect, $c1, $c2, 45.0
    $g.FillPath($brush, $path)
    $fontSize = [float]($size * 0.50)
    $font = New-Object System.Drawing.Font('Segoe UI', $fontSize, [System.Drawing.FontStyle]::Bold, [System.Drawing.GraphicsUnit]::Pixel)
    $sf = New-Object System.Drawing.StringFormat
    $sf.Alignment = [System.Drawing.StringAlignment]::Center
    $sf.LineAlignment = [System.Drawing.StringAlignment]::Center
    $sf.FormatFlags = [System.Drawing.StringFormatFlags]::NoClip
    $txt = [string][char]0x0627
    $g.DrawString($txt, $font, [System.Drawing.Brushes]::White, (New-Object System.Drawing.RectangleF 0, 0, $size, ([float]($size * 1.02))), $sf)
    $g.Dispose(); $brush.Dispose(); $font.Dispose(); $path.Dispose()
    return $bmp
}
function Save-Ico([System.Drawing.Bitmap]$bmp, [string]$path) {
    $sizes = @(16, 24, 32, 48, 64, 128, 256)
    $pngs = @()
    foreach ($s in $sizes) {
        $rs = New-Object System.Drawing.Bitmap $s, $s, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
        $g = [System.Drawing.Graphics]::FromImage($rs)
        $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
        $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
        $g.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
        $g.DrawImage($bmp, 0, 0, $s, $s)
        $g.Dispose()
        $ms = New-Object System.IO.MemoryStream
        $rs.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
        $pngs += ,@($s, $ms.ToArray())
        $rs.Dispose(); $ms.Dispose()
    }
    $fs = [System.IO.File]::Create($path)
    $bw = New-Object System.IO.BinaryWriter $fs
    $bw.Write([uint16]0); $bw.Write([uint16]1); $bw.Write([uint16]$pngs.Count)
    $offset = 6 + 16 * $pngs.Count
    foreach ($p in $pngs) {
        $sz = [int]$p[0]; $data = [byte[]]$p[1]
        $bb = 0; if ($sz -lt 256) { $bb = $sz }; $bw.Write([byte]$bb)
        $bb = 0; if ($sz -lt 256) { $bb = $sz }; $bw.Write([byte]$bb)
        $bw.Write([byte]0); $bw.Write([byte]0)
        $bw.Write([uint16]1); $bw.Write([uint16]32)
        $bw.Write([uint32]$data.Length); $bw.Write([uint32]$offset)
        $offset += $data.Length
    }
    foreach ($p in $pngs) { $bw.Write([byte[]]$p[1]) }
    $bw.Flush(); $bw.Dispose(); $fs.Dispose()
}
$out = $args[0]
$base = New-IconBitmap 512 $false
$on = New-IconBitmap 512 $true
$base.Save((Join-Path $out 'appicon.png'), [System.Drawing.Imaging.ImageFormat]::Png)
Save-Ico $base (Join-Path $out 'windows/icon.ico')
Save-Ico $base (Join-Path $out 'tray.ico')
Save-Ico $on (Join-Path $out 'tray-active.ico')
$base.Dispose(); $on.Dispose()
Write-Output "icons done"
