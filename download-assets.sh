#!/usr/bin/env bash
# Unduh aset dari Figma (URL sementara, kedaluwarsa 7 hari sejak 30 Nov 2026)
mkdir -p assets && cd assets
B=https://www.figma.com/api/mcp/asset
curl -L -o logo-big.png    $B/dd2bbd89-137f-4901-b6ad-54657ba8bc56.png
curl -L -o logo.png        $B/316a1330-d057-4ac8-ace5-f3bc08c5e4e2.png
curl -L -o nav-kasir.png   $B/3dfcbd7d-432a-43f4-9b6a-c384c2a3ca16.png
curl -L -o nav-riwayat.png $B/2c9216ac-ea18-4346-a655-bfc497c64f67.png
curl -L -o nav-laporan.png $B/50862c00-1e99-4351-ad15-a3149c319b2b.png
curl -L -o nav-menu.png    $B/7f8a02b2-e440-40c6-baf5-27919f9bf01d.png
curl -L -o nav-stok.png    $B/1f7172db-6acd-4a63-a5b5-b5885223bbd3.png
curl -L -o nav-profil.svg  $B/b5c00324-1d14-4684-9029-47b646de31c9.svg
curl -L -o menu-geprek.png $B/ce2fcb88-474b-4b2a-ab71-dc1af380bcca.png
curl -L -o menu-karaage.png $B/f1aa1d72-e58b-4837-ac6f-97c735670ec6.png
curl -L -o menu-katsu.png  $B/fbb7ce95-42a4-49ae-8eb3-5928ba00aa53.png
curl -L -o menu-kulit.png  $B/4157c478-72a5-4583-8797-3ec3b512956d.png
curl -L -o hapus.svg       $B/79fd54d7-15a4-4a94-8383-cf6b6f21df5d.svg
curl -L -o google.svg      $B/e280a864-5d09-468d-a3eb-a930149d9f9c.svg
curl -L -o eye.svg         $B/0091b1d6-54a9-43a9-a797-a8cd45dd45d6.svg
