# typed: false
# frozen_string_literal: true
#
# Homebrew Formula for veer.
#
# このファイルは Homebrew tap (例: github.com/issy20/homebrew-tap) に配置する
# 雛形。リリース時にバージョンと sha256 を更新してから tap リポジトリへ転記する。
#
# Sample:
#   brew tap issy20/tap
#   brew install veer

class Veer < Formula
  desc "AI-powered knowledge tree CLI built with Go and Bubble Tea"
  homepage "https://github.com/issy20/veer"
  version "0.0.0" # NOTE: リリース時に make スクリプトで置換
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/issy20/veer/releases/download/v#{version}/veer-#{version}-darwin-arm64"
      sha256 "TBD-darwin-arm64"
    else
      url "https://github.com/issy20/veer/releases/download/v#{version}/veer-#{version}-darwin-amd64"
      sha256 "TBD-darwin-amd64"
    end
  end

  on_linux do
    url "https://github.com/issy20/veer/releases/download/v#{version}/veer-#{version}-linux-amd64"
    sha256 "TBD-linux-amd64"
  end

  def install
    # ダウンロードされたバイナリファイル名 (veer-x.y.z-os-arch) を veer として配置
    binary = Dir["veer-*"].first
    bin.install binary => "veer"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/veer version")
  end
end
