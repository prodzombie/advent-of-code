module Day01 (frequencies, solve) where

import qualified Data.List as List
import Data.Map.Strict (Map)
import qualified Data.Map.Strict as Map

frequencies :: [Integer] -> Map Integer Int
frequencies = List.foldl' count Map.empty
  where
    count counts value = Map.insertWith (+) value 1 counts

solve :: String -> Either String (Integer, Integer)
solve _ = Left "2026 Day 1 is not implemented yet."
