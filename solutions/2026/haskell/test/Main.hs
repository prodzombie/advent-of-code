module Main (main) where

import qualified Day01
import qualified Data.Map.Strict as Map
import System.Exit (die)

main :: IO ()
main = do
  let expected = Map.fromList [(3, 1), (7, 2)]
      actual = Day01.frequencies [7, 3, 7]
  if actual == expected
    then pure ()
    else die ("Expected frequencies " ++ show expected ++ ", got " ++ show actual)

  case Day01.solve "sample\n" of
    Left _ -> pure ()
    Right _ -> die "Day 1 should report that the solver is pending."
