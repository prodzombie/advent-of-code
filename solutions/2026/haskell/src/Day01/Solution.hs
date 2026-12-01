module Day01.Solution (frequencies, solve) where

import Aoc.Parse (parseNatural, readLines)
import qualified Data.List as List
import Data.Map.Strict (Map)
import qualified Data.Map.Strict as Map
import Data.Ord (Down(..))

frequencies :: [Integer] -> Map Integer Int
frequencies values = Map.fromListWith (+) [(value, 1) | value <- values]

solve :: String -> Either String (Integer, Maybe Integer)
solve input = do
  values <- traverse (fmap toInteger . parseNatural) (readLines input)
  let counts = frequencies values
      entries = Map.toAscList counts
      multiplyFirstThree = product . map fst . take 3
  if Map.size counts < 3
    then Left "Expected at least three distinct values."
    else Right
      ( multiplyFirstThree (List.sortOn (Down . snd) entries)
      , Just (multiplyFirstThree (List.sortOn snd entries))
      )
