module Main (main) where

import qualified Day01.Solution as Day01
import qualified Data.Map.Strict as Map
import Test.Hspec (describe, hspec, it, shouldBe)

main :: IO ()
main = hspec $ do
  describe "frequencies" $
    it "counts repeated values" $
      Day01.frequencies [7, 3, 7] `shouldBe` Map.fromList [(3, 1), (7, 2)]

  let input = unlines
        [ "57", "57", "55", "57", "76", "78", "57"
        , "45", "43", "78", "43", "76", "43", "78"
        , "57", "45", "57", "76", "43", "43", "76"
        ]
  describe "solve" $ do
    let result = Day01.solve input
    it "returns 186276 for Part 1 of the sample" $
      fmap fst result `shouldBe` Right 186276
    it "returns 193050 for Part 2 of the sample" $
      fmap snd result `shouldBe` Right (Just 193050)
