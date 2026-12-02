module Main (main) where

import qualified Day02.Solution as Day02
import Test.Hspec (describe, hspec, it, shouldBe)

main :: IO ()
main = hspec $ do
  let waypoints = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
  describe "programDistance" $ do
    it "travels 1 step for program o" $
      Day02.programDistance waypoints 0 "o" `shouldBe` Right 1

    it "travels 6 steps for program r" $
      Day02.programDistance waypoints 0 "r" `shouldBe` Right 6

    it "travels 11 steps for program roygbv" $
      Day02.programDistance waypoints 0 "roygbv" `shouldBe` Right 11

    it "travels 30 steps for program vbgyor" $
      Day02.programDistance waypoints 0 "vbgyor" `shouldBe` Right 30

    it "travels 35 steps for program vvvvvv" $
      Day02.programDistance waypoints 0 "vvvvvv" `shouldBe` Right 35

  describe "rearrangeProgram" $
    it "rearranges rybryb to rrbbyy and travels 32 steps" $ do
      let result = do
            program <- Day02.rearrangeProgram waypoints 0 "rybryb"
            distance <- Day02.programDistance waypoints 0 program
            pure (program, distance)
      result `shouldBe` Right ("rrbbyy", 32)
