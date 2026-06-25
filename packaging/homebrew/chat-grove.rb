# typed: false
# frozen_string_literal: true
#
# Homebrew Formula for chat-grove.
#
# このファイルは Homebrew tap (例: github.com/issy20/homebrew-tap) に配置する
# 雛形。リリース時にバージョンと sha256 を更新してから tap リポジトリへ転記する。
#
# Sample:
#   brew tap issy20/tap
#   brew install chat-grove

class ChatGrove < Formula
  desc "AI-powered knowledge tree CLI built with Go and Bubble Tea"
  homepage "https://github.com/issy20/chat-grove"
  version "0.0.0" # NOTE: リリース時に make スクリプトで置換
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/issy20/chat-grove/releases/download/v#{version}/chatgrove-#{version}-darwin-arm64"
      sha256 "TBD-darwin-arm64"
    else
      url "https://github.com/issy20/chat-grove/releases/download/v#{version}/chatgrove-#{version}-darwin-amd64"
      sha256 "TBD-darwin-amd64"
    end
  end

  on_linux do
    url "https://github.com/issy20/chat-grove/releases/download/v#{version}/chatgrove-#{version}-linux-amd64"
    sha256 "TBD-linux-amd64"
  end

  def install
    # ダウンロードされたバイナリファイル名 (chatgrove-x.y.z-os-arch) を chatgrove として配置
    binary = Dir["chatgrove-*"].first
    bin.install binary => "chatgrove"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/chatgrove version")
  end
end
