"use client";

import { useState } from "react";
import { Tag } from "./ui/Tag";
import { Pagination } from "./ui/Pagination";

/**
 * Discovered hostnames as tags, a page at a time. A large organisation's logs
 * list hundreds; all at once is a wall nobody reads.
 */
export function HostnameList({
  hostnames,
  pageSize = 30,
}: {
  hostnames: string[];
  pageSize?: number;
}) {
  const [page, setPage] = useState(1);
  const visible = hostnames.slice((page - 1) * pageSize, page * pageSize);

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-1.5">
        {visible.map((host) => (
          <Tag key={host} scheme="neutral">
            {host}
          </Tag>
        ))}
      </div>
      <Pagination
        label="Hostnames"
        page={page}
        pageSize={pageSize}
        total={hostnames.length}
        onPage={setPage}
      />
    </div>
  );
}
